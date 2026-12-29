import {
  Crown,
  HandCoins,
  LoaderCircle,
  LogOut,
  Minus,
  Plus,
  RotateCcw,
  Shield,
  Swords,
  Trophy,
} from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { PlayerEmblem } from "@/components/Emblem";
import { Modal } from "@/components/Modal";
import { ResourceCard, ResourceIcon } from "@/components/Resources";
import { cn } from "@/lib/cn";
import { countsTotal } from "@/lib/game";
import { PLAYER_COLOR_META, RESOURCE_META, RESOURCES } from "@/lib/theme";
import type { LogEntry, PlayerView, Resource, ResourceCounts, View } from "@/protocol/game.gen";

/* -------------------------------------------------------------------------- */
/*                                  Discard                                   */
/* -------------------------------------------------------------------------- */

interface DiscardModalProps {
  open: boolean;
  owed: number;
  hand: ResourceCounts;
  pending: boolean;
  onConfirm: (picked: ResourceCounts) => void;
}

/** Forced discard on a seven: steppers make the exact half easy to choose. */
export function DiscardModal({ open, owed, hand, pending, onConfirm }: DiscardModalProps) {
  const [picked, setPicked] = useState<ResourceCounts>({
    brick: 0,
    lumber: 0,
    wool: 0,
    grain: 0,
    ore: 0,
  });
  const total = countsTotal(picked);

  // Reset the selection whenever the modal opens or the required count changes,
  // but preserve it while other players finish their own discards.
  useEffect(() => {
    if (open) setPicked({ brick: 0, lumber: 0, wool: 0, grain: 0, ore: 0 });
  }, [open, owed]);

  const change = (resource: Resource, delta: number) => {
    setPicked((cur) => {
      const nextValue = cur[resource] + delta;
      if (nextValue < 0 || nextValue > hand[resource]) return cur;
      if (delta > 0 && total >= owed) return cur;
      return { ...cur, [resource]: nextValue };
    });
  };

  return (
    <Modal
      open={open}
      onOpenChange={() => undefined}
      dismissible={false}
      title={`Discard ${owed} card${owed === 1 ? "" : "s"}`}
      description="A seven was rolled and you hold more than seven resource cards. Choose half, rounded down, to return to the bank."
      footer={
        <button
          type="button"
          className="btn btn-coral w-full sm:w-auto"
          disabled={total !== owed || pending}
          onClick={() => onConfirm(picked)}
        >
          {pending ? (
            <LoaderCircle className="h-4 w-4 animate-spin" />
          ) : (
            <HandCoins className="h-4 w-4" />
          )}
          {total === owed
            ? `Discard ${owed} card${owed === 1 ? "" : "s"}`
            : `Choose ${owed - total} more`}
        </button>
      }
    >
      <div className="space-y-2">
        {RESOURCES.map((resource) => {
          const meta = RESOURCE_META[resource];
          return (
            <div
              key={resource}
              className="flex items-center gap-3 rounded-2xl border border-ink/10 bg-white/50 px-3 py-2.5"
            >
              <span
                className="grid h-10 w-10 shrink-0 place-items-center rounded-xl text-white"
                style={{
                  background: `linear-gradient(155deg, ${meta.light}, ${meta.color} 55%, ${meta.dark})`,
                }}
              >
                <ResourceIcon resource={resource} className="h-6 w-6" />
              </span>
              <div className="min-w-0 flex-1">
                <p className="text-sm font-extrabold text-ink">{meta.label}</p>
                <p className="text-xs font-semibold text-ink-faint">You hold {hand[resource]}</p>
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  aria-label={`Discard one fewer ${meta.label}`}
                  className="grid h-9 w-9 place-items-center rounded-full border border-ink/15 bg-white text-ink transition hover:bg-ink/5 disabled:opacity-30"
                  disabled={picked[resource] === 0}
                  onClick={() => change(resource, -1)}
                >
                  <Minus className="h-4 w-4" />
                </button>
                <span className="w-7 text-center text-lg font-black tabular-nums text-ink">
                  {picked[resource]}
                </span>
                <button
                  type="button"
                  aria-label={`Discard one more ${meta.label}`}
                  className="grid h-9 w-9 place-items-center rounded-full border border-ink/15 bg-white text-ink transition hover:bg-ink/5 disabled:opacity-30"
                  disabled={picked[resource] >= hand[resource] || total >= owed}
                  onClick={() => change(resource, 1)}
                >
                  <Plus className="h-4 w-4" />
                </button>
              </div>
            </div>
          );
        })}
      </div>
    </Modal>
  );
}

/* -------------------------------------------------------------------------- */
/*                                   Steal                                    */
/* -------------------------------------------------------------------------- */

interface StealModalProps {
  open: boolean;
  /** Visible target players, in the same order as indices. */
  targets: PlayerView[];
  /** Original seat indices from the server's legal.stealTargets. */
  indices: number[];
  pending: boolean;
  onPick: (target: number) => void;
}

/** Choose which adjacent rival to rob after moving the robber. */
export function StealModal({ open, targets, indices, pending, onPick }: StealModalProps) {
  return (
    <Modal
      open={open}
      onOpenChange={() => undefined}
      dismissible={false}
      title="Who gets a visit from the robber?"
      description="Pick one rival beside the robber. You'll take one random resource card from their hand."
    >
      <div className="space-y-2.5">
        {targets.map((player, index) => (
          <button
            key={player.id}
            type="button"
            className="group flex w-full items-center gap-3 rounded-2xl border border-ink/10 bg-white/55 p-3 text-left transition hover:border-coral/50 hover:bg-white"
            disabled={pending}
            onClick={() => onPick(indices[index] ?? index)}
          >
            <PlayerEmblem color={player.color} size="lg" />
            <span className="min-w-0 flex-1">
              <span className="flex items-center gap-2 text-base font-extrabold text-ink">
                {player.name}
                {player.isYou && <span className="chip chip-paper text-[0.6rem]">You</span>}
              </span>
              <span className="mt-0.5 block text-xs font-semibold text-ink-faint">
                {player.resourceCount} resource card{player.resourceCount === 1 ? "" : "s"} in hand
              </span>
            </span>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-coral/12 px-3 py-1.5 text-xs font-extrabold text-coral-deep transition group-hover:bg-coral group-hover:text-white">
              <Swords className="h-3.5 w-3.5" /> Steal
            </span>
          </button>
        ))}
      </div>
    </Modal>
  );
}

/* -------------------------------------------------------------------------- */
/*                              Year of Plenty                                */
/* -------------------------------------------------------------------------- */

interface YearOfPlentyProps {
  open: boolean;
  picksRemaining: number;
  bank: ResourceCounts;
  pending: boolean;
  onPick: (resource: Resource) => void;
}

/** Pick two resources from the bank, one click per card. */
export function YearOfPlentyModal({
  open,
  picksRemaining,
  bank,
  pending,
  onPick,
}: YearOfPlentyProps) {
  return (
    <Modal
      open={open}
      onOpenChange={() => undefined}
      dismissible={false}
      title="Year of Plenty"
      description={`Take ${picksRemaining === 1 ? "one more resource" : "any two resources"} from the bank. You can pick the same kind twice if the bank has copies.`}
    >
      <div className="flex flex-wrap justify-center gap-2.5 sm:gap-3">
        {RESOURCES.map((resource) => (
          <ResourceCard
            key={resource}
            resource={resource}
            count={bank[resource]}
            size="md"
            disabled={bank[resource] === 0 || pending || picksRemaining <= 0}
            onClick={() => onPick(resource)}
          />
        ))}
      </div>
      <p className="mt-4 text-center text-xs font-bold uppercase tracking-[0.13em] text-ink-faint">
        {picksRemaining} pick{picksRemaining === 1 ? "" : "s"} remaining
      </p>
    </Modal>
  );
}

/* -------------------------------------------------------------------------- */
/*                                 Monopoly                                   */
/* -------------------------------------------------------------------------- */

interface MonopolyProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  pending: boolean;
  onPick: (resource: Resource) => void;
}

/** Pick the resource to monopolize; closing the modal cancels the play. */
export function MonopolyModal({ open, onOpenChange, pending, onPick }: MonopolyProps) {
  return (
    <Modal
      open={open}
      onOpenChange={onOpenChange}
      title="Monopoly — choose a resource"
      description="Every rival must hand over all of their cards of that resource. Close this panel to keep the card for later."
    >
      <div className="flex flex-wrap justify-center gap-2.5 sm:gap-3">
        {RESOURCES.map((resource) => (
          <button
            key={resource}
            type="button"
            disabled={pending}
            onClick={() => onPick(resource)}
            className="rounded-[1.35rem] transition hover:-translate-y-1 disabled:opacity-50"
            aria-label={`Monopolize ${RESOURCE_META[resource].label}`}
          >
            <ResourceCard resource={resource} size="md" />
          </button>
        ))}
      </div>
    </Modal>
  );
}

/* -------------------------------------------------------------------------- */
/*                                  Game over                                 */
/* -------------------------------------------------------------------------- */

interface GameOverProps {
  open: boolean;
  view: View;
  isHost: boolean;
  pending: boolean;
  onRematch: () => void;
  onLeave: () => void;
}

function rankMedal(rank: number) {
  if (rank === 0)
    return { bg: "linear-gradient(160deg,#ffe08a,#f2b441 55%,#c98a1f)", icon: Trophy };
  if (rank === 1)
    return { bg: "linear-gradient(160deg,#f2f4f5,#c0cbd0 55%,#8d9ba2)", icon: Shield };
  if (rank === 2)
    return { bg: "linear-gradient(160deg,#f1c39a,#cb875a 55%,#995f38)", icon: Shield };
  return { bg: "linear-gradient(160deg,#f7ead0,#d9c39d)", icon: null };
}

/** Final standings with every hidden card revealed, plus rematch controls. */
export function GameOverModal({ open, view, isHost, pending, onRematch, onLeave }: GameOverProps) {
  const standings = useMemo(
    () =>
      view.players
        .map((player, index) => ({ player, index }))
        .sort((a, b) => b.player.victoryPoints - a.player.victoryPoints || a.index - b.index),
    [view.players],
  );
  const winner = view.players[view.winner];
  const winnerColor = winner ? PLAYER_COLOR_META[winner.color]?.label : undefined;

  return (
    <Modal
      open={open}
      onOpenChange={() => undefined}
      dismissible={false}
      title={
        <span className="flex items-center gap-3">
          <span className="grid h-11 w-11 place-items-center rounded-2xl bg-gold/25 text-gold-deep">
            <Trophy className="h-6 w-6" />
          </span>
          <span>
            {winner?.name ?? "Someone"} wins!
            <span className="mt-0.5 block text-sm font-bold tracking-normal text-ink-soft">
              {winner?.victoryPoints ?? 10} victory points ·{" "}
              {winnerColor ? `${winnerColor} pieces settle the island` : "finest settler"}
            </span>
          </span>
        </span>
      }
      description="Every hidden card is on the table now. Three cheers for the winner — and one more round?"
      footer={
        <>
          <button type="button" className="btn btn-paper" onClick={onLeave}>
            <LogOut className="h-4 w-4" /> Leave table
          </button>
          {isHost ? (
            <button
              type="button"
              className="btn btn-primary"
              disabled={pending}
              onClick={onRematch}
            >
              {pending ? (
                <LoaderCircle className="h-4 w-4 animate-spin" />
              ) : (
                <RotateCcw className="h-4 w-4" />
              )}
              {pending ? "Setting up rematch…" : "Start a rematch"}
            </button>
          ) : (
            <span className="inline-flex items-center gap-2 rounded-full bg-ink/[0.06] px-3.5 py-2 text-xs font-extrabold text-ink-soft">
              <LoaderCircle className="h-3.5 w-3.5 animate-spin text-gold-deep" />
              Waiting for the host to start a rematch
            </span>
          )}
        </>
      }
    >
      <div className="space-y-2.5">
        {standings.map(({ player, index: originalIndex }, rank) => {
          const medal = rankMedal(rank);
          const MedalIcon = medal.icon;
          const hand = player.resources;
          const devCounts = player.devCards ?? [];
          return (
            <div
              key={player.id}
              className={cn(
                "flex flex-wrap items-center gap-3 rounded-2xl border px-3.5 py-3",
                rank === 0 ? "border-gold-deep/40 bg-gold/15" : "border-ink/10 bg-white/50",
              )}
            >
              <span
                className="grid h-9 w-9 shrink-0 place-items-center rounded-full text-sm font-black text-ink shadow-sm"
                style={{ background: medal.bg }}
              >
                {MedalIcon ? <MedalIcon className="h-4 w-4" /> : rank + 1}
              </span>
              <PlayerEmblem color={player.color} size="md" />
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-extrabold text-ink">{player.name}</span>
                  {player.isHost && (
                    <span className="inline-flex items-center gap-1 rounded-full bg-ink/8 px-2 py-0.5 text-[0.58rem] font-extrabold uppercase tracking-wider text-ink-soft">
                      <Crown className="h-3 w-3" /> Host
                    </span>
                  )}
                  {player.isYou && <span className="chip chip-paper text-[0.58rem]">You</span>}
                </div>
                <p className="mt-0.5 text-xs font-semibold text-ink-faint">
                  {player.settlementsLeft !== undefined && (
                    <>
                      {5 - player.settlementsLeft} settlement
                      {5 - player.settlementsLeft === 1 ? "" : "s"} · {4 - player.citiesLeft} cit
                      {4 - player.citiesLeft === 1 ? "y" : "ies"} · {player.playedKnights} knight
                      {player.playedKnights === 1 ? "" : "s"}
                      {hand ? ` · ${countsTotal(hand)} cards left` : ""}
                    </>
                  )}
                </p>
                <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                  {player.longestRoad && (
                    <span className="chip chip-paper text-[0.6rem]">Longest Road +2</span>
                  )}
                  {player.largestArmy && (
                    <span className="chip chip-paper text-[0.6rem]">Largest Army +2</span>
                  )}
                  {devCounts
                    .filter((card) => card.kind === "victory_point")
                    .map((card) => (
                      <span key={card.id} className="chip chip-paper text-[0.6rem]">
                        ★ Hidden VP +1
                      </span>
                    ))}
                  {hand &&
                    RESOURCES.filter((r) => hand[r] > 0).map((r) => (
                      <span
                        key={r}
                        className="inline-flex items-center gap-1 rounded-full bg-ink/5 px-1.5 py-0.5 text-[0.62rem] font-extrabold text-ink-soft"
                      >
                        <ResourceIcon
                          resource={r}
                          className="h-3.5 w-3.5"
                          style={{ color: RESOURCE_META[r].color }}
                        />
                        {hand[r]}
                      </span>
                    ))}
                </div>
              </div>
              <div className="flex items-baseline gap-1 text-ink">
                <span className="text-2xl font-black leading-none tabular-nums">
                  {player.victoryPoints}
                </span>
                <span className="text-[0.62rem] font-extrabold uppercase tracking-wider text-ink-faint">
                  VP
                </span>
              </div>
              {originalIndex === view.winner && <span className="sr-only">Winner</span>}
            </div>
          );
        })}
      </div>
    </Modal>
  );
}

/* -------------------------------------------------------------------------- */
/*                                  Log modal                                 */
/* -------------------------------------------------------------------------- */

interface LogModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  log: LogEntry[];
}

export function LogModal({ open, onOpenChange, log }: LogModalProps) {
  const entries = [...log].reverse();
  return (
    <Modal
      open={open}
      onOpenChange={onOpenChange}
      title="Table talk"
      description="Every roll, build and bargain, newest first."
    >
      {entries.length === 0 ? (
        <p className="text-sm font-medium text-ink-soft">
          Nothing has happened yet. Roll some dice!
        </p>
      ) : (
        <ol className="max-h-[55vh] space-y-1.5 overflow-y-auto pr-1">
          {entries.map((entry) => (
            <li
              key={entry.id}
              className="flex items-start gap-2.5 rounded-xl bg-white/45 px-3 py-2 text-sm font-medium text-ink-soft"
            >
              <span
                className={cn(
                  "mt-1.5 h-2 w-2 shrink-0 rounded-full",
                  entry.kind === "roll" && "bg-gold-deep",
                  entry.kind === "build" && "bg-moss",
                  entry.kind === "trade" && "bg-cobalt",
                  entry.kind === "robber" && "bg-coral",
                  entry.kind === "dev" && "bg-plum",
                  entry.kind === "system" && "bg-ink-faint",
                )}
              />
              <span className="leading-relaxed">{entry.text}</span>
            </li>
          ))}
        </ol>
      )}
    </Modal>
  );
}
