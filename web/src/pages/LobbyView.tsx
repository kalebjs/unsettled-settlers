import {
  BookOpen,
  Check,
  Copy,
  Crown,
  Link2,
  LoaderCircle,
  Play,
  Share2,
  UserMinus,
  UserPlus,
  Users,
} from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import { Brand } from "@/components/Brand";
import { ConnectionBadge } from "@/components/ConnectionBadge";
import { PlayerEmblem } from "@/components/Emblem";
import { HowToPlayModal } from "@/components/HowToPlayModal";
import { copyText } from "@/lib/clipboard";
import { cn } from "@/lib/cn";
import { formatCode, inviteUrl } from "@/lib/game";
import { PLAYER_COLOR_META, PLAYER_COLORS } from "@/lib/theme";
import type { Board } from "@/protocol/board.gen";
import type { PlayerColor } from "@/protocol/game.gen";
import type { RoomView } from "@/protocol/room.gen";
import type { ConnectionStatus, RoomSocket } from "@/state/roomSocket";
import { BoardCanvas } from "@/three/LazyBoardCanvas";

interface LobbyViewProps {
  room: RoomView;
  socket: RoomSocket | null;
  connection: ConnectionStatus;
  sampleBoard?: Board;
}

/**
 * The waiting room: a warm invitation card on the left, seats and color
 * choices on the right, with the island diorama idling behind glass.
 */
export function LobbyView({ room, socket, connection, sampleBoard }: LobbyViewProps) {
  const [rulesOpen, setRulesOpen] = useState(false);
  const [pending, setPending] = useState<string | null>(null);
  const [copied, setCopied] = useState<"code" | "link" | null>(null);

  useEffect(() => {
    setPending(null);
  }, [room.version]);

  const online = connection === "connected";
  const players = room.players;
  const me = players.find((p) => p.isYou);
  const isHost = Boolean(me?.isHost);
  const host = players.find((p) => p.isHost);
  const seatsOpen = 4 - players.length;
  const link = inviteUrl(room.code);
  const canStart = isHost && players.length >= 3 && online;

  const availableColors = useMemo(() => {
    return PLAYER_COLORS.filter(
      (color) => color === me?.color || !players.some((p) => p.color === color),
    );
  }, [players, me?.color]);

  const copy = async (what: "code" | "link") => {
    const text = what === "code" ? formatCode(room.code) : link;
    const ok = await copyText(text);
    if (ok) {
      setCopied(what);
      window.setTimeout(() => setCopied((cur) => (cur === what ? null : cur)), 1600);
      toast.success(what === "code" ? "Invite code copied" : "Invite link copied");
    } else {
      toast.error("Couldn't copy automatically — select the code and copy it by hand.");
    }
  };

  const setColor = (color: PlayerColor) => {
    if (!socket || !online || !me || color === me.color) return;
    setPending(`color-${color}`);
    socket.sendLobby({ type: "set_color", color });
  };

  const kick = (targetId: string) => {
    if (!socket || !online) return;
    setPending(`kick-${targetId}`);
    socket.sendLobby({ type: "kick", target: targetId });
  };

  const start = () => {
    if (!socket || !canStart) return;
    setPending("start");
    socket.sendLobby({ type: "start" });
  };

  const hostAway = host && !host.connected;

  return (
    <div className="bg-page relative min-h-dvh overflow-hidden">
      {sampleBoard && (
        <div className="pointer-events-none absolute inset-0 opacity-80">
          <BoardCanvas board={sampleBoard} showcase />
        </div>
      )}
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_at_center,rgba(9,35,39,0.55)_0%,rgba(8,29,33,0.9)_72%,rgba(6,22,25,0.97)_100%)]" />

      <div className="relative z-10 flex min-h-dvh flex-col">
        <header className="flex items-center justify-between gap-3 px-4 py-4 sm:px-8">
          <Brand compact className="rounded-xl" />
          <div className="flex items-center gap-2">
            <ConnectionBadge status={connection} />
            <button
              type="button"
              className="btn btn-secondary hidden px-3.5 py-2 text-xs sm:inline-flex"
              onClick={() => setRulesOpen(true)}
            >
              <BookOpen className="h-4 w-4" /> How to play
            </button>
            <button
              type="button"
              className="btn btn-secondary grid h-9 w-9 place-items-center px-0 py-0 sm:hidden"
              onClick={() => setRulesOpen(true)}
              aria-label="How to play"
            >
              <BookOpen className="h-4 w-4" />
            </button>
          </div>
        </header>

        <main className="mx-auto flex w-full max-w-6xl flex-1 items-center px-4 pb-8 pt-1 sm:px-6">
          <div className="grid w-full items-stretch gap-5 lg:grid-cols-[1.04fr_0.96fr]">
            {/* Invitation card */}
            <section className="panel-paper animate-slide-up flex flex-col rounded-[2rem] p-5 sm:p-8">
              <p className="eyebrow text-gold-deep">Your table is open</p>
              <h1 className="text-balance mt-2 text-[2.2rem] font-black leading-[0.98] tracking-[-0.035em] text-ink sm:text-[2.8rem]">
                Invite your crew.
              </h1>
              <p className="mt-3 max-w-md text-[0.95rem] font-medium leading-relaxed text-ink-soft">
                Send this link to friends on any device. They'll pick a name and land right here in
                the lobby — no accounts, no fuss.
              </p>

              <div className="mt-5 rounded-2xl border border-ink/10 bg-white/55 p-4 shadow-[inset_0_2px_6px_rgba(23,48,47,0.06)]">
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <span className="block text-[0.62rem] font-extrabold uppercase tracking-[0.16em] text-ink-faint">
                      Table code
                    </span>
                    <span
                      className="mt-0.5 block text-[2.15rem] font-black leading-none tracking-[0.09em] text-ink sm:text-[2.6rem]"
                      data-testid="lobby-code"
                    >
                      {formatCode(room.code)}
                    </span>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <button
                      type="button"
                      className="btn btn-paper px-3.5 py-2.5 text-sm"
                      onClick={() => void copy("code")}
                    >
                      {copied === "code" ? (
                        <Check className="h-4 w-4" />
                      ) : (
                        <Copy className="h-4 w-4" />
                      )}
                      {copied === "code" ? "Copied" : "Copy code"}
                    </button>
                    <button
                      type="button"
                      className="btn btn-primary px-3.5 py-2.5 text-sm"
                      onClick={() => void copy("link")}
                    >
                      {copied === "link" ? (
                        <Check className="h-4 w-4" />
                      ) : (
                        <Link2 className="h-4 w-4" />
                      )}
                      {copied === "link" ? "Copied" : "Copy invite link"}
                    </button>
                  </div>
                </div>
                <div className="mt-3 flex items-center gap-2 rounded-xl bg-ink/[0.055] px-3 py-2">
                  <Share2 className="h-3.5 w-3.5 shrink-0 text-ink-faint" />
                  <span
                    className="truncate text-xs font-semibold text-ink-soft"
                    data-testid="invite-url"
                  >
                    {link}
                  </span>
                </div>
              </div>

              <div className="mt-auto pt-6">
                {isHost ? (
                  <>
                    <button
                      type="button"
                      className="btn btn-primary w-full py-3.5 text-base"
                      disabled={!canStart || pending === "start"}
                      onClick={start}
                    >
                      {pending === "start" ? (
                        <LoaderCircle className="h-5 w-5 animate-spin" />
                      ) : (
                        <Play className="h-5 w-5" />
                      )}
                      {pending === "start" ? "Shuffling the island…" : "Start game"}
                    </button>
                    <p className="mt-2.5 text-center text-sm font-semibold text-ink-soft">
                      {players.length < 3
                        ? `Need ${3 - players.length} more player${3 - players.length === 1 ? "" : "s"} to start.`
                        : players.length === 3
                          ? "Three settlers is plenty. You can also wait for a fourth."
                          : "Four settlers — the full island. Start whenever you're ready."}
                    </p>
                  </>
                ) : (
                  <div className="rounded-2xl border border-ink/10 bg-white/45 px-4 py-3.5 text-center">
                    <p className="flex items-center justify-center gap-2 text-sm font-extrabold text-ink">
                      <LoaderCircle className="h-4 w-4 animate-spin text-gold-deep" />
                      Waiting for {host?.name ?? "the host"} to start
                    </p>
                    <p className="mt-1 text-xs font-semibold text-ink-faint">
                      {hostAway
                        ? "The host stepped away for a moment."
                        : "Pick your color on the right while seats fill."}
                    </p>
                  </div>
                )}
              </div>
            </section>

            {/* Seats card */}
            <section
              className="panel animate-slide-up flex flex-col rounded-[2rem] p-5 text-cream [animation-delay:70ms] sm:p-6"
              style={{ animationFillMode: "both" }}
            >
              <div className="flex items-center justify-between gap-3">
                <div>
                  <p className="eyebrow">Around the table</p>
                  <h2 className="mt-1 flex items-center gap-2 text-2xl font-black tracking-[-0.025em]">
                    Seats
                    <span className="rounded-full bg-white/10 px-2.5 py-0.5 text-sm font-extrabold text-parchment/80">
                      {players.length}/4
                    </span>
                  </h2>
                </div>
                <Users className="h-6 w-6 text-foam/70" />
              </div>

              <div className="mt-4 flex flex-col gap-2.5">
                {players.map((player) => {
                  const meta = PLAYER_COLOR_META[player.color] ?? PLAYER_COLOR_META.crimson;
                  const isMe = player.isYou;
                  return (
                    <div
                      key={player.id}
                      className={cn(
                        "rounded-2xl border px-3.5 py-3 transition-colors",
                        isMe ? "border-gold/45 bg-gold/10" : "border-white/10 bg-white/[0.055]",
                      )}
                      data-testid={`seat-${player.name}`}
                    >
                      <div className="flex items-center gap-3">
                        <PlayerEmblem color={player.color} size="lg" muted={!player.connected} />
                        <div className="min-w-0 flex-1">
                          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                            <span className="truncate text-[1.02rem] font-extrabold text-cream">
                              {player.name}
                            </span>
                            {player.isHost && (
                              <span className="inline-flex items-center gap-1 rounded-full bg-gold/20 px-2 py-0.5 text-[0.6rem] font-extrabold uppercase tracking-wider text-gold">
                                <Crown className="h-3 w-3" /> Host
                              </span>
                            )}
                            {isMe && (
                              <span className="rounded-full bg-cream/15 px-2 py-0.5 text-[0.6rem] font-extrabold uppercase tracking-wider text-cream">
                                You
                              </span>
                            )}
                          </div>
                          <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs font-semibold text-parchment/65">
                            <span className="inline-flex items-center gap-1.5">
                              <span
                                className={cn(
                                  "h-1.5 w-1.5 rounded-full",
                                  player.connected ? "bg-foam" : "bg-parchment/30",
                                )}
                              />
                              {player.connected ? "Here" : "Away"}
                            </span>
                            <span>{meta.label} pieces</span>
                          </div>
                        </div>
                        {isHost && !isMe && (
                          <button
                            type="button"
                            className="grid h-8 w-8 place-items-center rounded-full text-parchment/45 transition hover:bg-coral/20 hover:text-coral"
                            aria-label={`Remove ${player.name} from the table`}
                            title={`Remove ${player.name}`}
                            disabled={!online || pending === `kick-${player.id}`}
                            onClick={() => kick(player.id)}
                          >
                            {pending === `kick-${player.id}` ? (
                              <LoaderCircle className="h-4 w-4 animate-spin" />
                            ) : (
                              <UserMinus className="h-4 w-4" />
                            )}
                          </button>
                        )}
                      </div>

                      {isMe && (
                        <div className="mt-3 flex flex-wrap items-center gap-2 border-t border-white/10 pt-2.5">
                          <span className="mr-1 text-[0.65rem] font-extrabold uppercase tracking-[0.13em] text-parchment/55">
                            Your color
                          </span>
                          {PLAYER_COLORS.map((color) => {
                            const colorMeta = PLAYER_COLOR_META[color];
                            const selected = player.color === color;
                            const taken = !availableColors.includes(color);
                            const busy = pending === `color-${color}`;
                            return (
                              <button
                                key={color}
                                type="button"
                                title={
                                  taken
                                    ? `${colorMeta.label} is taken`
                                    : `Choose ${colorMeta.label}`
                                }
                                aria-label={
                                  taken ? `${colorMeta.label} (taken)` : `Choose ${colorMeta.label}`
                                }
                                aria-pressed={selected}
                                disabled={taken || !online || busy}
                                onClick={() => setColor(color)}
                                className={cn(
                                  "relative grid h-9 w-9 place-items-center rounded-full transition",
                                  selected && "ring-2 ring-gold ring-offset-2 ring-offset-sea",
                                  !selected &&
                                    !taken &&
                                    "opacity-75 hover:-translate-y-0.5 hover:opacity-100",
                                  taken && "cursor-not-allowed opacity-25 grayscale",
                                )}
                              >
                                <PlayerEmblem color={color} size="md" />
                                {busy && (
                                  <span className="absolute inset-0 grid place-items-center rounded-full bg-sea-deep/60">
                                    <LoaderCircle className="h-4 w-4 animate-spin text-cream" />
                                  </span>
                                )}
                                {selected && (
                                  <span className="absolute -bottom-1 -right-1 grid h-4 w-4 place-items-center rounded-full bg-gold text-ink">
                                    <Check className="h-3 w-3" strokeWidth={3} />
                                  </span>
                                )}
                              </button>
                            );
                          })}
                        </div>
                      )}
                    </div>
                  );
                })}

                {Array.from({ length: seatsOpen }).map((_, index) => (
                  <div
                    key={`open-${index}`}
                    className="flex items-center gap-3 rounded-2xl border border-dashed border-white/15 bg-white/[0.025] px-3.5 py-3.5"
                  >
                    <span className="grid h-12 w-12 place-items-center rounded-full border border-dashed border-white/20 text-parchment/35">
                      <UserPlus className="h-5 w-5" />
                    </span>
                    <div>
                      <p className="text-sm font-extrabold text-parchment/70">Open seat</p>
                      <p className="text-xs font-semibold text-parchment/40">
                        Share the invite link to fill it.
                      </p>
                    </div>
                  </div>
                ))}
              </div>

              <p className="mt-auto pt-4 text-center text-[0.7rem] font-semibold leading-relaxed text-parchment/40">
                Every color has its own emblem, so pieces stay easy to tell apart.
              </p>
            </section>
          </div>
        </main>
      </div>

      <div className="grain-overlay" />
      <HowToPlayModal open={rulesOpen} onOpenChange={setRulesOpen} />
    </div>
  );
}
