import {
  ArrowLeftRight,
  CircleAlert,
  Crown,
  Dices,
  Hammer,
  Hand,
  Hourglass,
  ListChecks,
  LogOut,
  ScrollText,
  Sparkles,
  Trophy,
  X,
} from "lucide-react";
import { PlayerEmblem } from "@/components/Emblem";
import { ResourceCard } from "@/components/Resources";
import { cn } from "@/lib/cn";
import type { ActiveTargets } from "@/lib/game";
import { countsTotal, phaseInfo } from "@/lib/game";
import type { View } from "@/protocol/game.gen";

/* -------------------------------------------------------------------------- */
/*                                Player rail                                 */
/* -------------------------------------------------------------------------- */

export function PlayerRail({
  view,
  bare = false,
  className,
}: {
  view: View;
  bare?: boolean;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "flex flex-col gap-2.5",
        !bare && "panel rounded-[1.75rem] p-3 shadow-panel",
        className,
      )}
      data-testid="player-rail"
    >
      {!bare && (
        <div className="flex items-center justify-between px-1 pt-0.5">
          <span className="eyebrow text-[0.6rem]">Around the table</span>
          <span className="text-[0.65rem] font-extrabold text-parchment/50">
            Turn {Math.max(1, view.turn)}
          </span>
        </div>
      )}
      {view.players.map((player, index) => {
        const active = index === view.current && view.phase !== "game_over";
        return (
          <div
            key={player.id}
            className={cn(
              "rounded-2xl border px-3 py-2.5 transition-colors",
              active ? "border-gold/45 bg-gold/[0.11]" : "border-white/10 bg-white/[0.05]",
              !player.connected && "opacity-65",
            )}
            data-testid={`player-${player.name}`}
            data-active={active || undefined}
          >
            <div className="flex items-center gap-2.5">
              <div className="relative shrink-0">
                <PlayerEmblem color={player.color} size="md" muted={!player.connected} />
                {active && (
                  <span className="absolute -bottom-0.5 -right-0.5 grid h-4 w-4 place-items-center rounded-full bg-gold text-ink shadow-sm">
                    <Dices className="h-2.5 w-2.5" strokeWidth={3} />
                  </span>
                )}
              </div>
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-x-1.5 gap-y-0.5">
                  <span className="truncate text-[0.88rem] font-extrabold leading-tight text-cream">
                    {player.name}
                  </span>
                  {player.isHost && (
                    <Crown className="h-3 w-3 shrink-0 text-gold" aria-label="Host" />
                  )}
                  {player.isYou && (
                    <span className="rounded-full bg-cream/12 px-1.5 py-0.5 text-[0.52rem] font-extrabold uppercase tracking-wider text-parchment/75">
                      You
                    </span>
                  )}
                  {!player.connected && (
                    <span className="text-[0.56rem] font-extrabold uppercase tracking-wider text-parchment/40">
                      Away
                    </span>
                  )}
                </div>
                <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[0.64rem] font-bold text-parchment/55">
                  <span>
                    {player.resourceCount} card{player.resourceCount === 1 ? "" : "s"}
                  </span>
                  <span>{player.devCardCount} dev</span>
                  <span>
                    {player.playedKnights} knight{player.playedKnights === 1 ? "" : "s"}
                  </span>
                </div>
                <div className="mt-1 flex flex-wrap gap-1">
                  {player.longestRoad && (
                    <span className="rounded-full bg-gold/20 px-1.5 py-0.5 text-[0.55rem] font-extrabold uppercase tracking-wide text-gold">
                      Longest Road
                    </span>
                  )}
                  {player.largestArmy && (
                    <span className="rounded-full bg-coral/20 px-1.5 py-0.5 text-[0.55rem] font-extrabold uppercase tracking-wide text-coral">
                      Largest Army
                    </span>
                  )}
                </div>
              </div>
              <div
                className="shrink-0 text-right"
                title={
                  player.isYou
                    ? "Your victory points, including hidden victory point cards"
                    : "Victory points"
                }
              >
                <span className="block text-[1.55rem] font-black leading-none tabular-nums text-cream">
                  {player.victoryPoints}
                </span>
                <span className="mt-0.5 block text-[0.52rem] font-extrabold uppercase tracking-[0.14em] text-parchment/45">
                  VP
                </span>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                               Prompt banner                                */
/* -------------------------------------------------------------------------- */

interface PromptBannerProps {
  view: View;
  targets: ActiveTargets | null;
  listOpen: boolean;
  hasMode: boolean;
  online: boolean;
  onToggleList: () => void;
  onCancelMode: () => void;
}

const TONE_STYLES = {
  you: { icon: Sparkles, ring: "bg-gold/20 text-gold border-gold/30", chip: "YOUR TURN" },
  wait: { icon: Hourglass, ring: "bg-white/8 text-parchment/70 border-white/10", chip: "STAND BY" },
  danger: {
    icon: CircleAlert,
    ring: "bg-coral/20 text-coral border-coral/35",
    chip: "ACTION NEEDED",
  },
  done: { icon: Trophy, ring: "bg-gold/20 text-gold border-gold/30", chip: "GAME OVER" },
} as const;

/** Contextual instruction card: always tells the player what to do next. */
export function PromptBanner({
  view,
  targets,
  listOpen,
  hasMode,
  online,
  onToggleList,
  onCancelMode,
}: PromptBannerProps) {
  const info = phaseInfo(view);
  const tone = TONE_STYLES[info.tone];
  const Icon =
    info.tone === "you" && (view.phase === "roll" || view.phase === "setup_settlement")
      ? Dices
      : tone.icon;
  const canList = Boolean(targets && targets.ids.length > 0 && online);
  return (
    <div
      className="panel-soft pointer-events-auto w-full rounded-[1.4rem] px-3.5 py-3 shadow-panel sm:px-4"
      data-testid="phase-prompt"
    >
      <div className="flex items-start gap-3">
        <span
          className={cn("grid h-10 w-10 shrink-0 place-items-center rounded-2xl border", tone.ring)}
        >
          <Icon className="h-5 w-5" />
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
            <span className="text-[0.56rem] font-extrabold uppercase tracking-[0.16em] text-parchment/45">
              {tone.chip}
            </span>
            {view.phase !== "game_over" && view.turn > 0 && (
              <span className="text-[0.56rem] font-extrabold uppercase tracking-[0.16em] text-parchment/35">
                Turn {view.turn}
              </span>
            )}
          </div>
          <h2
            className="mt-0.5 text-balance text-[0.98rem] font-extrabold leading-tight tracking-[-0.01em] text-cream sm:text-[1.05rem]"
            data-testid="prompt-title"
          >
            {info.title}
          </h2>
          <p className="mt-1 text-[0.78rem] font-medium leading-snug text-parchment/65">
            {info.detail}
          </p>
          {(canList || hasMode) && (
            <div className="mt-2.5 flex flex-wrap gap-2">
              {canList && (
                <button
                  type="button"
                  className={cn(
                    "btn px-3 py-1.5 text-xs",
                    listOpen ? "btn-primary" : "btn-secondary",
                  )}
                  onClick={onToggleList}
                  data-testid="toggle-target-list"
                >
                  <ListChecks className="h-3.5 w-3.5" />
                  {listOpen ? "Hide list" : "Choose from list"}
                </button>
              )}
              {hasMode && (
                <button
                  type="button"
                  className="btn btn-secondary px-3 py-1.5 text-xs"
                  onClick={onCancelMode}
                >
                  <X className="h-3.5 w-3.5" /> Cancel placement
                </button>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                Resource hand                               */
/* -------------------------------------------------------------------------- */

const HAND_FAN = [
  { rotate: -4, y: 5 },
  { rotate: -2, y: 1 },
  { rotate: 0, y: 0 },
  { rotate: 2, y: 1 },
  { rotate: 4, y: 5 },
];

/** Your five resource stacks. Compact above the dock on phones; fan on wide screens. */
export function ResourceHand({ view, variant }: { view: View; variant: "compact" | "desktop" }) {
  const me = view.players[view.yourIndex];
  const hand = me?.resources;
  const cards = ["brick", "lumber", "wool", "grain", "ore"] as const;
  const total = countsTotal(hand);
  return (
    <div
      className={cn(
        "flex flex-col",
        variant === "compact" ? "items-center gap-1" : "items-start gap-2",
      )}
      data-testid={`hand-${variant}`}
    >
      <span className="inline-flex items-center gap-1.5 text-[0.62rem] font-extrabold uppercase tracking-[0.14em] text-parchment/55">
        <Hand className="h-3.5 w-3.5" />
        Your hand · {total} card{total === 1 ? "" : "s"}
      </span>
      <div className={cn("flex items-end", variant === "compact" ? "gap-1" : "gap-2")}>
        {cards.map((resource, index) => {
          const fan = HAND_FAN[index];
          const count = hand?.[resource] ?? 0;
          return (
            <div
              key={resource}
              style={{ transform: `rotate(${fan.rotate}deg) translateY(${fan.y}px)` }}
              className="origin-bottom"
            >
              <ResourceCard
                resource={resource}
                count={count}
                size={variant === "compact" ? "xs" : "md"}
                dimmed={count === 0}
              />
            </div>
          );
        })}
      </div>
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                 Action dock                                */
/* -------------------------------------------------------------------------- */

type PanelKind = "build" | "trade" | "dev" | null;

interface ActionDockProps {
  view: View;
  online: boolean;
  panel: PanelKind;
  onTogglePanel: (panel: Exclude<PanelKind, null>) => void;
  onRoll: () => void;
  onEndTurn: () => void;
}

/** Primary turn controls: roll, build, trade, development cards, end turn. */
export function ActionDock({
  view,
  online,
  panel,
  onTogglePanel,
  onRoll,
  onEndTurn,
}: ActionDockProps) {
  const mine = view.isYourTurn;
  const roll = mine && view.phase === "roll";
  const action = mine && view.phase === "action";
  if (!roll && !action) return null;

  const devCount = view.players[view.yourIndex]?.devCards?.length ?? 0;
  const offers = view.tradeOffers.length;

  return (
    <div
      className="panel-soft pointer-events-auto flex items-center gap-1.5 rounded-[1.5rem] p-1.5 shadow-panel"
      role="toolbar"
      aria-label="Turn actions"
    >
      {action && (
        <>
          <DockButton
            label="Build"
            icon={<Hammer className="h-4 w-4" />}
            active={panel === "build"}
            disabled={!online}
            onClick={() => onTogglePanel("build")}
            testId="dock-build"
          />
          <DockButton
            label="Trade"
            icon={<ArrowLeftRight className="h-4 w-4" />}
            active={panel === "trade"}
            badge={offers > 0 ? offers : undefined}
            disabled={!online}
            onClick={() => onTogglePanel("trade")}
            testId="dock-trade"
          />
          <DockButton
            label="Dev"
            icon={<ScrollText className="h-4 w-4" />}
            active={panel === "dev"}
            disabled={!online}
            onClick={() => onTogglePanel("dev")}
            testId="dock-dev"
          />
        </>
      )}
      {roll && devCount > 0 && (
        <DockButton
          label="Dev"
          icon={<ScrollText className="h-4 w-4" />}
          active={panel === "dev"}
          disabled={!online}
          onClick={() => onTogglePanel("dev")}
          testId="dock-dev"
        />
      )}
      {roll && (
        <button
          type="button"
          className="btn btn-primary h-11 whitespace-nowrap rounded-[1.1rem] px-4 text-sm sm:px-5"
          disabled={!online}
          onClick={onRoll}
          data-testid="roll-button"
        >
          <Dices className="h-4 w-4" /> Roll dice
        </button>
      )}
      {action && (
        <button
          type="button"
          className="btn btn-primary h-11 whitespace-nowrap rounded-[1.1rem] px-3.5 text-sm sm:px-4"
          disabled={!online}
          onClick={onEndTurn}
          data-testid="end-turn-button"
        >
          <LogOut className="h-4 w-4" /> End turn
        </button>
      )}
    </div>
  );
}

function DockButton({
  label,
  icon,
  active,
  badge,
  disabled,
  onClick,
  testId,
}: {
  label: string;
  icon: React.ReactNode;
  active?: boolean;
  badge?: number;
  disabled?: boolean;
  onClick: () => void;
  testId: string;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      data-testid={testId}
      aria-pressed={active}
      className={cn(
        "relative inline-flex h-11 items-center gap-1.5 whitespace-nowrap rounded-[1.1rem] border px-2.5 text-xs font-extrabold transition sm:px-3.5 sm:text-sm",
        active
          ? "border-gold/60 bg-gold/20 text-cream"
          : "border-white/10 bg-white/[0.06] text-parchment/80 hover:bg-white/[0.12] hover:text-cream",
        disabled && "opacity-40",
      )}
    >
      {icon}
      {label}
      {badge !== undefined && (
        <span className="absolute -right-1.5 -top-1.5 grid h-5 min-w-5 place-items-center rounded-full bg-coral px-1 text-[0.62rem] font-black text-white shadow-sm">
          {badge}
        </span>
      )}
    </button>
  );
}
