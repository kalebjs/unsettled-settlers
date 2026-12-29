import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate, useParams } from "@tanstack/react-router";
import {
  ArrowLeft,
  ArrowRight,
  BookOpen,
  DoorOpen,
  LoaderCircle,
  MapPin,
  Users,
} from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { Brand } from "@/components/Brand";
import { HowToPlayModal } from "@/components/HowToPlayModal";
import { api, errorMessage, validateDisplayName } from "@/lib/api";
import { formatCode, normalizeCode } from "@/lib/game";
import { BoardCanvas } from "@/three/LazyBoardCanvas";

/** Invite landing page: preview the table, pick a name, then join its lobby. */
export function JoinPage() {
  const params = useParams({ from: "/join/$code" });
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const normalized = normalizeCode(params.code);

  const [name, setName] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [rulesOpen, setRulesOpen] = useState(false);

  const previewQuery = useQuery({
    queryKey: ["preview", normalized],
    queryFn: () => api.previewGame(normalized),
    enabled: normalized.length === 4,
    retry: false,
  });
  const sessionQuery = useQuery({ queryKey: ["session"], queryFn: api.getSession });
  const boardQuery = useQuery({
    queryKey: ["sample-board"],
    queryFn: api.sampleBoard,
    staleTime: Infinity,
  });

  useEffect(() => {
    const existing = sessionQuery.data;
    if (existing) setName((current) => current || existing.displayName);
  }, [sessionQuery.data]);

  const handleJoin = async (event?: FormEvent) => {
    event?.preventDefault();
    setError(null);
    const valid = validateDisplayName(name);
    if (!valid.ok) {
      setError(valid.error);
      return;
    }
    setBusy(true);
    try {
      const session = await api.setSession(valid.value);
      queryClient.setQueryData(["session"], session);
      const joined = await api.joinGame(normalized);
      await navigate({ to: "/game/$code", params: { code: joined.code } });
    } catch (err) {
      const message = errorMessage(err);
      setError(message);
      // A full/started table should refresh the preview state behind the card.
      void queryClient.invalidateQueries({ queryKey: ["preview", normalized] });
    } finally {
      setBusy(false);
    }
  };

  const preview = previewQuery.data;
  const previewError = previewQuery.error ? errorMessage(previewQuery.error) : null;
  const canJoin = Boolean(preview && preview.status === "lobby" && preview.joinable);
  const codeValid = normalized.length === 4;

  return (
    <div className="bg-page relative flex min-h-dvh flex-col overflow-hidden">
      {boardQuery.data && (
        <div className="pointer-events-none absolute inset-0 lg:left-[36%]">
          <BoardCanvas board={boardQuery.data} showcase />
        </div>
      )}
      <div className="pointer-events-none absolute inset-0 bg-[linear-gradient(90deg,rgba(8,31,35,0.98)_0%,rgba(9,35,39,0.92)_36%,rgba(9,35,39,0.42)_66%,rgba(9,35,39,0.12)_100%)]" />
      <div className="pointer-events-none absolute inset-x-0 bottom-0 h-40 bg-gradient-to-t from-sea-deep/90 to-transparent" />

      <div className="relative z-10 flex min-h-dvh flex-col">
        <header className="flex items-center justify-between px-5 py-5 sm:px-8 lg:px-12">
          <Link to="/" aria-label="Unsettled Settlers home" className="rounded-xl">
            <Brand />
          </Link>
          <button
            type="button"
            className="btn btn-secondary text-sm"
            onClick={() => setRulesOpen(true)}
          >
            <BookOpen className="h-4 w-4" />
            How to play
          </button>
        </header>

        <main className="mx-auto flex w-full max-w-[1520px] flex-1 items-center px-5 pb-12 sm:px-8 lg:px-12">
          <div className="panel-paper w-full max-w-[540px] animate-slide-up rounded-[2rem] p-6 sm:p-8">
            {!codeValid && (
              <InviteMessage
                icon={<MapPin className="h-6 w-6" />}
                eyebrow="Invite code"
                title="That code looks a little short."
                body="Invite codes have four characters, like K7-2Q. Check the link or ask your host to send it again."
              />
            )}

            {codeValid && previewQuery.isPending && (
              <div
                className="flex flex-col items-start gap-4 py-4"
                role="status"
                aria-live="polite"
              >
                <span className="grid h-12 w-12 place-items-center rounded-2xl bg-gold/25 text-gold-deep">
                  <LoaderCircle className="h-6 w-6 animate-spin" />
                </span>
                <div>
                  <p className="eyebrow text-gold-deep">Finding your table</p>
                  <h1 className="mt-1 text-3xl font-black tracking-[-0.03em] text-ink">
                    Checking code {formatCode(normalized)}…
                  </h1>
                </div>
              </div>
            )}

            {codeValid && previewError && (
              <InviteMessage
                icon={<DoorOpen className="h-6 w-6" />}
                eyebrow="Hmm…"
                title="That invite code doesn't match an open table."
                body={previewError}
                actions={
                  <>
                    <button
                      type="button"
                      className="btn btn-paper"
                      onClick={() => void previewQuery.refetch()}
                    >
                      Try again
                    </button>
                    <Link to="/" className="btn btn-primary">
                      <ArrowLeft className="h-4 w-4" /> Back home
                    </Link>
                  </>
                }
              />
            )}

            {preview && canJoin && (
              <>
                <div className="flex items-start justify-between gap-4">
                  <div>
                    <p className="eyebrow text-gold-deep">You're invited</p>
                    <h1 className="mt-1.5 text-balance text-[2.2rem] font-black leading-[1.02] tracking-[-0.035em] text-ink sm:text-[2.6rem]">
                      Pull up a chair.
                    </h1>
                    <p className="mt-2 text-sm font-medium leading-relaxed text-ink-soft">
                      Your friends saved you a seat at this table. Pick a name and jump in.
                    </p>
                  </div>
                  <div className="hidden shrink-0 rotate-3 rounded-2xl border-2 border-dashed border-gold-deep/50 bg-gold/20 px-4 py-3 text-center sm:block">
                    <span className="block text-[0.6rem] font-extrabold uppercase tracking-[0.16em] text-gold-deep">
                      Table code
                    </span>
                    <span className="mt-0.5 block text-2xl font-black tracking-[0.08em] text-ink">
                      {preview.displayCode}
                    </span>
                  </div>
                </div>

                <div className="mt-5 flex flex-wrap items-center gap-2">
                  <span className="chip chip-paper">
                    <Users className="h-3.5 w-3.5" />
                    {preview.playerCount} of {preview.maxPlayers} seated
                  </span>
                  <span className="chip chip-paper">
                    {preview.maxPlayers - preview.playerCount} seat
                    {preview.maxPlayers - preview.playerCount === 1 ? "" : "s"} open
                  </span>
                  <span className="chip chip-paper sm:hidden">Code {preview.displayCode}</span>
                </div>

                <form onSubmit={handleJoin} className="mt-6">
                  <label
                    htmlFor="join-name"
                    className="text-[0.72rem] font-extrabold uppercase tracking-[0.14em] text-ink-soft"
                  >
                    What should we call you?
                  </label>
                  <div className="mt-1.5 flex flex-col gap-2.5 sm:flex-row">
                    <input
                      id="join-name"
                      name="name"
                      className="field min-w-0 flex-1"
                      placeholder="e.g. Maya"
                      value={name}
                      onChange={(event) => {
                        setName(event.target.value);
                        setError(null);
                      }}
                      maxLength={24}
                      autoFocus
                      autoComplete="nickname"
                      autoCapitalize="words"
                      spellCheck={false}
                      aria-invalid={error ? true : undefined}
                      aria-describedby={error ? "join-error" : undefined}
                    />
                    <button
                      type="submit"
                      className="btn btn-primary shrink-0 whitespace-nowrap px-5"
                      disabled={busy}
                    >
                      {busy ? (
                        <LoaderCircle className="h-4 w-4 animate-spin" />
                      ) : (
                        <ArrowRight className="h-4 w-4" />
                      )}
                      {busy ? "Joining…" : "Take a seat"}
                    </button>
                  </div>
                  {error && (
                    <p
                      id="join-error"
                      role="alert"
                      className="mt-2 text-sm font-bold text-coral-deep"
                    >
                      {error}
                    </p>
                  )}
                  <p className="mt-4 text-xs font-semibold leading-relaxed text-ink-faint">
                    Names are unique at the table. The game starts once 3 or 4 players are seated
                    and the host gives the word. Your seat is remembered on this device.
                  </p>
                </form>
              </>
            )}

            {preview && !canJoin && (
              <InviteMessage
                icon={<DoorOpen className="h-6 w-6" />}
                eyebrow={`Table ${preview.displayCode}`}
                title={
                  preview.status === "lobby"
                    ? "This table is already full."
                    : preview.status === "playing"
                      ? "This game is already underway."
                      : "This game has wrapped up."
                }
                body={
                  preview.status === "lobby"
                    ? `All ${preview.maxPlayers} seats are taken. Ask the host to start a rematch, or open a fresh table of your own.`
                    : preview.status === "playing"
                      ? "The host can open a rematch once the game ends. For now, you can start a table of your own."
                      : "The final scores are in. Start a new table to get revenge."
                }
                actions={
                  <Link to="/" className="btn btn-primary">
                    <ArrowLeft className="h-4 w-4" /> Open your own table
                  </Link>
                }
              />
            )}
          </div>
        </main>
      </div>

      <div className="grain-overlay" />
      <HowToPlayModal open={rulesOpen} onOpenChange={setRulesOpen} />
    </div>
  );
}

function InviteMessage({
  icon,
  eyebrow,
  title,
  body,
  actions,
}: {
  icon: React.ReactNode;
  eyebrow: string;
  title: string;
  body: string;
  actions?: React.ReactNode;
}) {
  return (
    <div>
      <span className="grid h-12 w-12 place-items-center rounded-2xl bg-coral/15 text-coral-deep">
        {icon}
      </span>
      <p className="eyebrow mt-4 text-gold-deep">{eyebrow}</p>
      <h1 className="mt-1.5 text-balance text-[1.9rem] font-black leading-[1.04] tracking-[-0.03em] text-ink sm:text-[2.2rem]">
        {title}
      </h1>
      <p className="mt-2.5 text-sm font-medium leading-relaxed text-ink-soft">{body}</p>
      <div className="mt-6 flex flex-wrap gap-2.5">
        {actions ?? (
          <Link to="/" className="btn btn-primary">
            <ArrowLeft className="h-4 w-4" /> Back home
          </Link>
        )}
      </div>
    </div>
  );
}
