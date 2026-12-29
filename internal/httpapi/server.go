// Package httpapi exposes the REST and WebSocket interface and serves the
// embedded single-page app. Cookies carry opaque guest session tokens; tokens
// are stored hashed, and all mutations are same-origin checked.
package httpapi

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
	"github.com/kalebsmith/unsettled-settlers/internal/room"
	"github.com/kalebsmith/unsettled-settlers/internal/store"
)

const (
	defaultCookieName = "us_session"
	maxBodyBytes      = 4 << 10
	maxNameRunes      = 24
)

// Config holds deployment-specific HTTP settings.
type Config struct {
	// PublicURL is the canonical external origin (for example
	// https://settlers.example.com). Empty means derive everything from the
	// request, which is ideal for LAN use.
	PublicURL string
	// CookieSecure forces the Secure cookie attribute. When false, the cookie
	// is Secure only when PublicURL is https.
	CookieSecure bool
	// SessionTTL is how long a guest identity lasts. Defaults to 180 days.
	SessionTTL time.Duration
}

// Server wires HTTP handlers to the room hub and store.
type Server struct {
	hub   *room.Hub
	store store.Store
	cfg   Config
	log   *slog.Logger
	web   fs.FS
	mux   *http.ServeMux
}

// New constructs the HTTP server. webFS is the built frontend (web.Dist()).
func New(hub *room.Hub, st store.Store, cfg Config, webFS fs.FS, log *slog.Logger) *Server {
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = 180 * 24 * time.Hour
	}
	if log == nil {
		log = slog.Default()
	}
	if cfg.PublicURL != "" && strings.HasPrefix(strings.ToLower(cfg.PublicURL), "https://") {
		cfg.CookieSecure = true
	}
	s := &Server{hub: hub, store: st, cfg: cfg, log: log, web: webFS}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/session", s.handleGetSession)
	mux.HandleFunc("POST /api/session", s.handleCreateSession)
	mux.HandleFunc("POST /api/games", s.handleCreateGame)
	mux.HandleFunc("GET /api/games/{code}", s.handlePreview)
	mux.HandleFunc("POST /api/games/{code}/join", s.handleJoin)
	mux.HandleFunc("GET /api/ws/games/{code}", s.handleWS)
	mux.HandleFunc("GET /api/board/sample", s.handleSampleBoard)
	mux.HandleFunc("/api/", s.handleAPINotFound)
	mux.HandleFunc("/", s.handleStatic)
	s.mux = mux
	return s
}

// Handler returns the complete HTTP handler with security headers and panic
// recovery.
func (s *Server) Handler() http.Handler {
	return s.recoverMiddleware(s.headersMiddleware(s.mux))
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("panic serving request", "panic", rec, "method", r.Method, "path", r.URL.Path)
				writeError(w, http.StatusInternalServerError, "Something went wrong on the server.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) headersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self' ws: wss:; worker-src 'self' blob:; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// decodeJSON reads a size-limited JSON body. Empty bodies are allowed when
// allowEmpty is true (for endpoints whose input is optional).
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, allowEmpty bool) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if allowEmpty && errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

// sameOrigin rejects cross-site browser writes. Non-browser clients that omit
// Origin (for example curl or tests) are allowed; browsers always send Origin
// on cross-site POST requests.
func (s *Server) sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	if s.cfg.PublicURL != "" {
		if pub, err := url.Parse(s.cfg.PublicURL); err == nil && strings.EqualFold(pub.Host, u.Host) {
			return true
		}
	}
	return false
}

// validateName returns the cleaned display name, or a user-facing message
// explaining why the name cannot be used.
func validateName(raw string) (name, problem string) {
	name = strings.TrimSpace(raw)
	if name == "" {
		return "", "Enter a name so friends know who you are."
	}
	if utf8.RuneCountInString(name) > maxNameRunes {
		return "", fmt.Sprintf("Names can be at most %d characters.", maxNameRunes)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", "Names can't contain control characters."
		}
	}
	return name, ""
}

func (s *Server) cookieName() string { return defaultCookieName }

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Server) sessionFromRequest(r *http.Request) (store.Session, bool) {
	c, err := r.Cookie(s.cookieName())
	if err != nil || c.Value == "" {
		return store.Session{}, false
	}
	sess, err := s.store.SessionByTokenHash(r.Context(), hashToken(c.Value), time.Now())
	if err != nil {
		return store.Session{}, false
	}
	return sess, true
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cookieName(), Value: token, Path: "/", HttpOnly: true,
		Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
		Expires: time.Now().Add(s.cfg.SessionTTL), MaxAge: int(s.cfg.SessionTTL.Seconds()),
	})
}

type sessionResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.sessionFromRequest(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"session": nil})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session": sessionResponse{ID: sess.ID, DisplayName: sess.DisplayName}})
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "Cross-site requests are not allowed.")
		return
	}
	var req struct {
		DisplayName string `json:"displayName"`
	}
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "Send a valid JSON body.")
		return
	}
	name, problem := validateName(req.DisplayName)
	if problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	now := time.Now()
	if existing, ok := s.sessionFromRequest(r); ok {
		if err := s.store.UpdateSessionName(r.Context(), existing.ID, name, now, now.Add(s.cfg.SessionTTL)); err != nil {
			s.log.Error("update session name", "error", err)
			writeError(w, http.StatusInternalServerError, "We couldn't update your name. Please try again.")
			return
		}
		// Refresh the cookie lifetime alongside the session row.
		if c, err := r.Cookie(s.cookieName()); err == nil {
			s.setSessionCookie(w, c.Value)
		}
		writeJSON(w, http.StatusOK, map[string]any{"session": sessionResponse{ID: existing.ID, DisplayName: name}})
		return
	}
	id, err := randomID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "We couldn't create your player. Please try again.")
		return
	}
	token, err := randomToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "We couldn't create your player. Please try again.")
		return
	}
	sess := store.Session{
		ID: id, TokenHash: hashToken(token), DisplayName: name,
		CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(s.cfg.SessionTTL),
	}
	if err := s.store.CreateSession(r.Context(), sess); err != nil {
		s.log.Error("create session", "error", err)
		writeError(w, http.StatusInternalServerError, "We couldn't create your player. Please try again.")
		return
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusCreated, map[string]any{"session": sessionResponse{ID: id, DisplayName: name}})
}

func (s *Server) requireSession(w http.ResponseWriter, r *http.Request) (store.Session, bool) {
	sess, ok := s.sessionFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Enter your name first so we can seat you.")
		return store.Session{}, false
	}
	return sess, true
}

func (s *Server) handleCreateGame(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "Cross-site requests are not allowed.")
		return
	}
	sess, ok := s.requireSession(w, r)
	if !ok {
		return
	}
	view, err := s.hub.CreateGame(r.Context(), sess.ID, sess.DisplayName)
	if err != nil {
		s.writeHubError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{
		"code": view.Code, "displayCode": room.FormatCode(view.Code), "path": "/game/" + view.Code,
	})
}

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	preview, err := s.hub.Preview(r.Context(), r.PathValue("code"))
	if err != nil {
		s.writeHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "Cross-site requests are not allowed.")
		return
	}
	sess, ok := s.requireSession(w, r)
	if !ok {
		return
	}
	view, err := s.hub.Join(r.Context(), r.PathValue("code"), sess.ID, sess.DisplayName)
	if err != nil {
		s.writeHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"code": view.Code, "displayCode": room.FormatCode(view.Code), "path": "/game/" + view.Code,
	})
}

func (s *Server) handleSampleBoard(w http.ResponseWriter, _ *http.Request) {
	seedBytes := make([]byte, 8)
	if _, err := rand.Read(seedBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "Could not roll a board.")
		return
	}
	var seed uint64
	for _, b := range seedBytes {
		seed = seed<<8 | uint64(b)
	}
	writeJSON(w, http.StatusOK, board.Generate(seed))
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireSession(w, r)
	if !ok {
		return
	}
	code := room.NormalizeCode(r.PathValue("code"))
	// Membership is checked after the upgrade so the browser receives a clean
	// 1008 close frame (instead of an opaque handshake failure that clients
	// would retry forever).
	opts := &websocket.AcceptOptions{}
	if s.cfg.PublicURL != "" {
		if pub, err := url.Parse(s.cfg.PublicURL); err == nil && pub.Host != "" {
			opts.OriginPatterns = append(opts.OriginPatterns, pub.Hostname())
		}
	}
	conn, err := websocket.Accept(w, r, opts)
	if err != nil {
		s.log.Warn("websocket accept failed", "error", err, "code", code)
		return
	}
	defer func() { _ = conn.CloseNow() }()
	s.hub.ServeConn(r.Context(), code, sess.ID, conn)
}

func (s *Server) handleAPINotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "That API endpoint does not exist.")
}

func (s *Server) writeHubError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "Something went wrong on the server."
	switch {
	case errors.Is(err, room.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, room.ErrInvalid):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, room.ErrFull), errors.Is(err, room.ErrStarted), errors.Is(err, room.ErrNameTaken), errors.Is(err, room.ErrConflict):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, room.ErrForbidden), errors.Is(err, room.ErrNotMember):
		status, message = http.StatusForbidden, err.Error()
	default:
		var userErr *room.UserError
		if errors.As(err, &userErr) {
			status, message = http.StatusBadRequest, userErr.Msg
		} else {
			s.log.Error("request failed", "error", err)
		}
	}
	writeError(w, status, message)
}

// handleStatic serves the embedded SPA with long-lived caching for hashed
// assets and an index.html fallback for client-side routes.
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.web == nil {
		http.Error(w, "frontend not built", http.StatusServiceUnavailable)
		return
	}
	upath := path.Clean("/" + r.URL.Path)
	name := strings.TrimPrefix(upath, "/")
	if name == "" {
		name = "index.html"
	}
	// Serve a real file when it exists; otherwise fall back to the SPA shell.
	if name != "index.html" {
		if f, err := fs.Stat(s.web, name); err == nil && !f.IsDir() {
			s.serveWebFile(w, r, name, strings.HasPrefix(name, "assets/"))
			return
		}
	}
	if _, err := fs.Stat(s.web, "index.html"); err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, "Frontend bundle not built. Run `pnpm build` in web and rebuild the server.\n")
		return
	}
	s.serveWebFile(w, r, "index.html", false)
}

func (s *Server) serveWebFile(w http.ResponseWriter, r *http.Request, name string, immutable bool) {
	data, err := fs.ReadFile(s.web, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ctype := mime.TypeByExtension(path.Ext(name))
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", ctype)
	if immutable {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

// SplitHostPort returns a host and numeric port for logging LAN URLs. It is a
// tiny helper so main does not need to duplicate listen-address parsing.
func ListenPort(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return "8080"
	}
	return port
}
