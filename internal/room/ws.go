package room

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	// maxMessageBytes bounds a single browser message. Commands are tiny; this
	// leaves ample room for JSON while preventing abuse.
	maxMessageBytes = 16 << 10
	clientQueueSize = 64
	writeTimeout    = 5 * time.Second
)

// client is one WebSocket subscriber. Writes happen in a dedicated goroutine
// so room locks are never held while doing network I/O.
type client struct {
	playerID   string
	conn       *websocket.Conn
	send       chan []byte
	done       chan struct{}
	writerDone chan struct{}
	once       sync.Once
}

func (c *client) kill() {
	c.once.Do(func() { close(c.done) })
}

// enqueue queues a message without blocking. A client that cannot keep up is
// disconnected; it will reconnect and receive a fresh snapshot.
func (c *client) enqueue(data []byte) {
	if len(data) == 0 {
		return
	}
	select {
	case c.send <- data:
	case <-c.done:
	default:
		c.kill()
	}
}

func (c *client) writePump(log *slog.Logger) {
	defer close(c.writerDone)
	write := func(data []byte) bool {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		defer cancel()
		if err := c.conn.Write(ctx, websocket.MessageText, data); err != nil {
			return false
		}
		return true
	}
	for {
		select {
		case data := <-c.send:
			if !write(data) {
				c.kill()
				_ = c.conn.CloseNow()
				return
			}
		case <-c.done:
			// Flush already-queued notices (for example "removed") before closing.
			for {
				select {
				case data := <-c.send:
					if !write(data) {
						_ = c.conn.CloseNow()
						return
					}
				default:
					_ = c.conn.Close(websocket.StatusNormalClosure, "bye")
					return
				}
			}
		}
	}
}

// CanConnect authorizes a WebSocket upgrade before it happens.
func (h *Hub) CanConnect(ctx context.Context, rawCode, playerID string) error {
	r, err := h.getRoom(ctx, rawCode)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.playerIndexLocked(playerID) < 0 {
		return userErr(ErrNotMember, "You're not seated at this table. Join with the invite code first.")
	}
	if !r.rec.ExpiresAt.After(h.now()) {
		return userErr(ErrNotFound, "That table has expired.")
	}
	return nil
}

// ServeConn registers a WebSocket, sends the initial snapshot, broadcasts
// presence, reads commands until disconnect and then cleans up.
func (h *Hub) ServeConn(ctx context.Context, rawCode, playerID string, conn *websocket.Conn) {
	conn.SetReadLimit(maxMessageBytes)
	r, err := h.getRoom(ctx, rawCode)
	if err != nil {
		_ = conn.Close(websocket.StatusPolicyViolation, "room not found")
		return
	}
	c := &client{
		playerID: playerID, conn: conn,
		send: make(chan []byte, clientQueueSize), done: make(chan struct{}), writerDone: make(chan struct{}),
	}

	r.mu.Lock()
	if r.playerIndexLocked(playerID) < 0 {
		r.mu.Unlock()
		_ = conn.Close(websocket.StatusPolicyViolation, "not seated at this table")
		return
	}
	r.clients[c] = struct{}{}
	r.online[playerID]++
	initial := r.stateBytesLocked(playerID, nil)
	// Other players should see this player's presence dot light up.
	r.broadcastLocked(nil, c)
	r.mu.Unlock()

	go c.writePump(h.log)
	c.enqueue(initial)
	h.log.Debug("websocket connected", "code", r.rec.Code, "player", playerID)

	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			break
		}
		if typ != websocket.MessageText {
			_ = conn.Close(websocket.StatusUnsupportedData, "text messages only")
			break
		}
		var msg ClientMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			r.mu.Lock()
			r.sendErrorLocked(c, "That message wasn't valid JSON.")
			r.mu.Unlock()
			continue
		}
		r.handleClientMessage(ctx, playerID, c, msg)
	}

	r.mu.Lock()
	delete(r.clients, c)
	if r.online[playerID] > 0 {
		r.online[playerID]--
		if r.online[playerID] == 0 {
			delete(r.online, playerID)
		}
	}
	c.kill()
	r.broadcastLocked(nil, nil)
	r.mu.Unlock()
	<-c.writerDone
	h.log.Debug("websocket disconnected", "code", r.rec.Code, "player", playerID)
}

// Close terminates all live WebSocket connections. Durable state is already
// saved; clients will reconnect after the server restarts.
func (h *Hub) Close() {
	h.mu.Lock()
	rooms := make([]*Room, 0, len(h.rooms))
	for _, r := range h.rooms {
		rooms = append(rooms, r)
	}
	h.mu.Unlock()
	for _, r := range rooms {
		r.mu.Lock()
		for c := range r.clients {
			c.kill()
		}
		r.mu.Unlock()
	}
}
