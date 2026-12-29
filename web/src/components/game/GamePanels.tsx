import {
  ArrowLeftRight,
  ArrowRight,
  Check,
  Crown,
  Hammer,
  Handshake,
  ListChecks,
  Minus,
  Plus,
  ScrollText,
  Ship,
  Sparkles,
  X,
} from "lucide-react";
import { useMemo, useState } from "react";
import { ResourceIcon, ResourcePips } from "@/components/Resources";
import { cn } from "@/lib/cn";
import type { ActiveTargets, PlacementMode, TargetKind } from "@/lib/game";
import {
  COSTS,
  countsTotal,
  DEV_META,
  formatCounts,
  offerTargetName,
  targetLabel,
} from "@/lib/game";
import { RESOURCE_META, RESOURCES } from "@/lib/theme";
import type { Board } from "@/protocol/board.gen";
import type { DevCardView, OfferInput, Resource, ResourceCounts, View } from "@/protocol/game.gen";

/* -------------------------------------------------------------------------- */
/*                                 Build menu                                 */
/* -------------------------------------------------------------------------- */

interface BuildPanelProps {
  view: View;
  onChooseMode: (mode: PlacementMode) => void;
  onClose: () => void;
}

const BUILD_OPTIONS: { mode: PlacementMode; label: string; blurb: string }[] = [
  { mode: "road", label: "Road", blurb: "Chunky wooden path along an empty route." },
  { mode: "settlement", label: "Settlement", blurb: "Worth 1 VP. Must connect to your roads." },
  { mode: "city", label: "City", blurb: "Upgrade one of your settlements for +1 VP." },
];

/** Build picker: choosing an option turns on board placement mode. */
export function BuildPanel({ view, onChooseMode, onClose }: BuildPanelProps) {
  const legal = view.legal;
  const counts: Record<PlacementMode, number> = {
    road: legal.roadEdges?.length ?? 0,
    settlement: legal.settlementVertices?.length ?? 0,
    city: legal.cityVertices?.length ?? 0,
  };
  return (
    <div className="panel-paper max-h-[min(72vh,40rem)] overflow-y-auto rounded-[1.75rem] p-4 sm:p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="eyebrow text-gold-deep">Construction</p>
          <h2 className="mt-0.5 flex items-center gap-2 text-xl font-black tracking-[-0.02em] text-ink">
            <Hammer className="h-5 w-5" /> What are we building?
          </h2>
        </div>
        <button
          type="button"
          onClick={onClose}
          aria-label="Close build menu"
          className="grid h-8 w-8 place-items-center rounded-full bg-ink/5 text-ink-soft hover:bg-ink/10"
        >
          <X className="h-4 w-4" />
        </button>
      </div>
      <div className="mt-3 space-y-2">
        {BUILD_OPTIONS.map((option) => {
          const available = counts[option.mode] > 0;
          return (
            <button
              key={option.mode}
              type="button"
              disabled={!available}
              onClick={() => onChooseMode(option.mode)}
              className={cn(
                "group flex w-full items-center gap-3 rounded-2xl border px-3 py-2.5 text-left transition",
                available
                  ? "border-ink/10 bg-white/55 hover:border-gold-deep/50 hover:bg-white"
                  : "cursor-not-allowed border-ink/5 bg-ink/[0.03] opacity-55",
              )}
              data-testid={`build-${option.mode}`}
            >
              <span
                className="grid h-11 w-11 shrink-0 place-items-center rounded-xl text-white shadow-sm"
                style={{
                  background:
                    option.mode === "road"
                      ? "linear-gradient(160deg,#f2b441,#d08e24)"
                      : option.mode === "settlement"
                        ? "linear-gradient(160deg,#6aa77f,#3f7d55)"
                        : "linear-gradient(160deg,#f58a6c,#c74e33)",
                }}
              >
                {option.mode === "road" ? (
                  <Ship className="h-5 w-5" />
                ) : option.mode === "settlement" ? (
                  <Hammer className="h-5 w-5" />
                ) : (
                  <Crown className="h-5 w-5" />
                )}
              </span>
              <span className="min-w-0 flex-1">
                <span className="flex flex-wrap items-center gap-2">
                  <span className="text-base font-extrabold text-ink">{option.label}</span>
                  <span className="rounded-lg bg-ink/85 px-2 py-1">
                    <ResourcePips counts={COSTS[option.mode]} />
                  </span>
                </span>
                <span className="mt-1 block text-xs font-semibold leading-snug text-ink-faint">
                  {available
                    ? `${option.blurb} · ${counts[option.mode]} spot${counts[option.mode] === 1 ? "" : "s"} open`
                    : "No legal spot or not enough resources right now."}
                </span>
              </span>
              {available && (
                <ArrowRight className="h-4 w-4 shrink-0 text-ink-faint transition group-hover:translate-x-0.5 group-hover:text-gold-deep" />
              )}
            </button>
          );
        })}
      </div>
      <p className="mt-3 text-xs font-semibold leading-relaxed text-ink-faint">
        After choosing, glowing spots appear on the island. Tap one to build — or use{" "}
        <b>Choose from list</b>.
      </p>
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                Dev cards                                   */
/* -------------------------------------------------------------------------- */

interface DevPanelProps {
  view: View;
  onPlay: (card: DevCardView) => void;
  onBuy: () => void;
  onClose: () => void;
}

/** Development cards in hand plus the purchase button. */
export function DevPanel({ view, onPlay, onBuy, onClose }: DevPanelProps) {
  const me = view.players[view.yourIndex];
  const cards = me?.devCards ?? [];
  const canBuy = view.legal.canBuyDev;
  return (
    <div className="panel-paper max-h-[min(72vh,42rem)] overflow-y-auto rounded-[1.75rem] p-4 sm:p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="eyebrow text-gold-deep">Development</p>
          <h2 className="mt-0.5 flex items-center gap-2 text-xl font-black tracking-[-0.02em] text-ink">
            <ScrollText className="h-5 w-5" /> Your cards
          </h2>
        </div>
        <button
          type="button"
          onClick={onClose}
          aria-label="Close development cards"
          className="grid h-8 w-8 place-items-center rounded-full bg-ink/5 text-ink-soft hover:bg-ink/10"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <div className="mt-3 rounded-2xl border border-ink/10 bg-white/50 p-3">
        <div className="flex flex-wrap items-center gap-2.5">
          <span
            className="grid h-10 w-10 shrink-0 place-items-center rounded-xl text-white"
            style={{ background: "linear-gradient(160deg,#6b4d7a,#3f2c4c)" }}
          >
            <Sparkles className="h-5 w-5" />
          </span>
          <div className="min-w-0 flex-1">
            <p className="text-sm font-extrabold text-ink">Buy a development card</p>
            <div className="mt-1 flex flex-wrap items-center gap-2">
              <span className="rounded-lg bg-ink/85 px-2 py-1">
                <ResourcePips counts={COSTS.dev} />
              </span>
              <span className="text-xs font-semibold text-ink-faint">
                {view.devDeckCount} left in the deck
              </span>
            </div>
          </div>
          <button
            type="button"
            className="btn btn-primary px-4 py-2.5 text-sm"
            disabled={!canBuy}
            onClick={onBuy}
            data-testid="buy-dev"
          >
            <Plus className="h-4 w-4" /> Buy card
          </button>
        </div>
      </div>

      {cards.length === 0 ? (
        <div className="mt-3 rounded-2xl border border-dashed border-ink/15 px-4 py-6 text-center">
          <p className="text-sm font-extrabold text-ink">No development cards yet.</p>
          <p className="mt-1 text-xs font-semibold text-ink-faint">
            Buy one above — it could be a Knight, a progress card, or a hidden victory point.
          </p>
        </div>
      ) : (
        <div className="mt-3 space-y-2">
          {cards.map((card) => {
            const meta = DEV_META[card.kind];
            return (
              <div
                key={card.id}
                className="flex items-center gap-3 rounded-2xl border border-ink/10 bg-white/55 p-3"
              >
                <span
                  className="grid h-11 w-11 shrink-0 place-items-center rounded-xl text-xl font-black text-white shadow-sm"
                  style={{
                    background: `linear-gradient(160deg, color-mix(in srgb, ${meta.tint} 75%, white), ${meta.tint} 55%, color-mix(in srgb, ${meta.tint} 60%, black))`,
                  }}
                >
                  {meta.glyph}
                </span>
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-extrabold text-ink">{meta.label}</p>
                  <p className="mt-0.5 text-xs font-semibold leading-snug text-ink-faint">
                    {meta.blurb}
                  </p>
                </div>
                {card.kind === "victory_point" ? (
                  <span className="chip chip-paper whitespace-nowrap text-[0.62rem]">
                    Counts for +1 VP
                  </span>
                ) : card.playable ? (
                  <button
                    type="button"
                    className="btn btn-primary shrink-0 px-3.5 py-2 text-xs"
                    onClick={() => onPlay(card)}
                    data-testid={`play-dev-${card.kind}`}
                  >
                    Play
                  </button>
                ) : (
                  <span className="chip chip-paper whitespace-nowrap text-[0.62rem]">
                    {view.phase === "roll" || view.phase === "action"
                      ? "Not playable now"
                      : "Wait for your action phase"}
                  </span>
                )}
              </div>
            );
          })}
        </div>
      )}
      <p className="mt-3 text-xs font-semibold leading-relaxed text-ink-faint">
        One development card per turn. You can't play a card on the turn you buy it (except
        revealing a victory point to win).
      </p>
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                  Trading                                   */
/* -------------------------------------------------------------------------- */

interface TradePanelProps {
  view: View;
  onBankTrade: (give: Resource, receive: Resource) => boolean;
  onCreateOffer: (offer: OfferInput) => boolean;
  onAcceptOffer: (offerId: number) => void;
  onCancelOffer: (offerId: number) => void;
  onClose: () => void;
}

const ZERO: ResourceCounts = { brick: 0, lumber: 0, wool: 0, grain: 0, ore: 0 };

/** Trade ledger: bank trades, a domestic offer builder, and open offers. */
export function TradePanel({
  view,
  onBankTrade,
  onCreateOffer,
  onAcceptOffer,
  onCancelOffer,
  onClose,
}: TradePanelProps) {
  const me = view.players[view.yourIndex];
  const hand = me?.resources ?? ZERO;
  const canAct = view.phase === "action" && view.isYourTurn;
  const rates = view.legal.rates ?? {};
  const [giveRes, setGiveRes] = useState<Resource | null>(null);
  const [receiveRes, setReceiveRes] = useState<Resource | null>(null);
  const [offerGive, setOfferGive] = useState<ResourceCounts>(ZERO);
  const [offerWant, setOfferWant] = useState<ResourceCounts>(ZERO);
  const [target, setTarget] = useState<string>("everyone");
  const [formError, setFormError] = useState<string | null>(null);

  const rateFor = (resource: Resource) => (canAct ? (rates[resource] ?? 4) : 4);
  const bankGiveOptions = RESOURCES.filter((r) => hand[r] >= rateFor(r));
  const bankReady = Boolean(
    giveRes && receiveRes && hand[giveRes] >= rateFor(giveRes) && view.bank[receiveRes] > 0,
  );
  const giveTotal = countsTotal(offerGive);
  const wantTotal = countsTotal(offerWant);
  const offerReady = giveTotal > 0 && wantTotal > 0;

  const changeOffer = (side: "give" | "want", resource: Resource, delta: number) => {
    setFormError(null);
    if (side === "give") {
      setOfferGive((cur) => {
        const next = cur[resource] + delta;
        if (next < 0 || next > hand[resource]) return cur;
        return { ...cur, [resource]: next };
      });
    } else {
      setOfferWant((cur) => {
        const next = cur[resource] + delta;
        if (next < 0 || next > 9) return cur;
        return { ...cur, [resource]: next };
      });
    }
  };

  const submitOffer = () => {
    if (!offerReady) return;
    const numericTarget = target === "everyone" ? undefined : Number(target);
    const sent = onCreateOffer({
      give: offerGive,
      want: offerWant,
      ...(numericTarget === undefined ? {} : { target: numericTarget }),
    });
    if (sent) {
      setOfferGive(ZERO);
      setOfferWant(ZERO);
      setFormError(null);
    } else {
      setFormError("That offer couldn't be sent. Check your connection and try again.");
    }
  };

  const submitBank = () => {
    if (!bankReady || !giveRes || !receiveRes) return;
    const sent = onBankTrade(giveRes, receiveRes);
    if (sent) {
      setGiveRes(null);
      setReceiveRes(null);
    }
  };

  const otherPlayers = view.players
    .map((p, i) => ({ p, i }))
    .filter(({ i }) => i !== view.yourIndex);
  const offerList = view.tradeOffers;

  return (
    <div className="panel-paper max-h-[min(76vh,46rem)] overflow-y-auto rounded-[1.75rem] p-4 sm:p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="eyebrow text-gold-deep">Market day</p>
          <h2 className="mt-0.5 flex items-center gap-2 text-xl font-black tracking-[-0.02em] text-ink">
            <Handshake className="h-5 w-5" /> Trade
          </h2>
        </div>
        <button
          type="button"
          onClick={onClose}
          aria-label="Close trade panel"
          className="grid h-8 w-8 place-items-center rounded-full bg-ink/5 text-ink-soft hover:bg-ink/10"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      {/* Bank & harbors */}
      <section className="mt-3 rounded-2xl border border-ink/10 bg-white/50 p-3.5">
        <div className="flex items-center justify-between gap-2">
          <h3 className="flex items-center gap-2 text-sm font-extrabold text-ink">
            <Ship className="h-4 w-4 text-gold-deep" /> Bank & harbors
          </h3>
          <span className="text-[0.65rem] font-extrabold uppercase tracking-wider text-ink-faint">
            {canAct ? "Your rates" : "Only on your turn"}
          </span>
        </div>
        <div className="mt-2.5 grid gap-3 sm:grid-cols-[1fr_auto_1fr] sm:items-center">
          <div>
            <p className="mb-1.5 text-[0.62rem] font-extrabold uppercase tracking-[0.12em] text-ink-faint">
              Give
            </p>
            <div className="grid grid-cols-2 gap-1.5 sm:grid-cols-1">
              {RESOURCES.map((r) => {
                const rate = rateFor(r);
                const enough = hand[r] >= rate;
                const selected = giveRes === r;
                return (
                  <button
                    key={r}
                    type="button"
                    disabled={!canAct || !enough}
                    onClick={() => {
                      setGiveRes(selected ? null : r);
                      if (receiveRes === r) setReceiveRes(null);
                    }}
                    className={cn(
                      "flex items-center gap-2 rounded-xl border px-2.5 py-1.5 text-left text-xs font-extrabold transition disabled:opacity-40",
                      selected
                        ? "border-gold-deep bg-gold/20 text-ink"
                        : "border-ink/10 bg-white/60 text-ink-soft enabled:hover:bg-white",
                    )}
                    aria-pressed={selected}
                  >
                    <ResourceIcon
                      resource={r}
                      className="h-4 w-4"
                      style={{ color: RESOURCE_META[r].dark }}
                    />
                    <span className="flex-1">{RESOURCE_META[r].label}</span>
                    <span className="rounded-md bg-ink/8 px-1.5 py-0.5 text-[0.62rem] tabular-nums text-ink-faint">
                      {rate}:1 · {hand[r]}
                    </span>
                  </button>
                );
              })}
            </div>
          </div>
          <ArrowRight className="mx-auto hidden h-5 w-5 text-ink-faint sm:block" />
          <div>
            <p className="mb-1.5 text-[0.62rem] font-extrabold uppercase tracking-[0.12em] text-ink-faint">
              Receive from bank
            </p>
            <div className="grid grid-cols-2 gap-1.5 sm:grid-cols-1">
              {RESOURCES.map((r) => {
                const selected = receiveRes === r;
                const disabled = !canAct || !giveRes || r === giveRes || view.bank[r] === 0;
                return (
                  <button
                    key={r}
                    type="button"
                    disabled={disabled}
                    onClick={() => setReceiveRes(r)}
                    className={cn(
                      "flex items-center gap-2 rounded-xl border px-2.5 py-1.5 text-left text-xs font-extrabold transition disabled:opacity-40",
                      selected
                        ? "border-gold-deep bg-gold/20 text-ink"
                        : "border-ink/10 bg-white/60 text-ink-soft enabled:hover:bg-white",
                    )}
                    aria-pressed={selected}
                  >
                    <ResourceIcon
                      resource={r}
                      className="h-4 w-4"
                      style={{ color: RESOURCE_META[r].dark }}
                    />
                    <span className="flex-1">{RESOURCE_META[r].label}</span>
                    <span className="rounded-md bg-ink/8 px-1.5 py-0.5 text-[0.62rem] tabular-nums text-ink-faint">
                      bank {view.bank[r]}
                    </span>
                  </button>
                );
              })}
            </div>
          </div>
        </div>
        <button
          type="button"
          className="btn btn-primary mt-3 w-full py-2.5 text-sm"
          disabled={!bankReady}
          onClick={submitBank}
          data-testid="bank-trade-submit"
        >
          <ArrowLeftRight className="h-4 w-4" />
          {bankReady && giveRes && receiveRes
            ? `Trade ${rateFor(giveRes)} ${RESOURCE_META[giveRes].label.toLowerCase()} for 1 ${RESOURCE_META[receiveRes].label.toLowerCase()}`
            : bankGiveOptions.length === 0
              ? "Not enough cards for a bank trade yet"
              : "Choose cards to trade"}
        </button>
      </section>

      {/* Domestic offer builder */}
      {canAct && (
        <section className="mt-3 rounded-2xl border border-ink/10 bg-white/50 p-3.5">
          <h3 className="flex items-center gap-2 text-sm font-extrabold text-ink">
            <Handshake className="h-4 w-4 text-coral-deep" /> Offer a deal to rivals
          </h3>
          <div className="mt-2 overflow-hidden rounded-xl border border-ink/10 bg-white/55">
            <div className="grid grid-cols-[1fr_auto_auto] items-center gap-2 border-b border-ink/10 bg-ink/[0.04] px-2.5 py-1.5 text-[0.6rem] font-extrabold uppercase tracking-[0.12em] text-ink-faint">
              <span>Resource</span>
              <span className="w-24 text-center">You give</span>
              <span className="w-24 text-center">You want</span>
            </div>
            {RESOURCES.map((r) => (
              <div
                key={r}
                className="grid grid-cols-[1fr_auto_auto] items-center gap-2 border-b border-ink/5 px-2.5 py-1.5 last:border-b-0"
              >
                <span className="flex min-w-0 items-center gap-2 text-xs font-extrabold text-ink">
                  <ResourceIcon
                    resource={r}
                    className="h-4 w-4 shrink-0"
                    style={{ color: RESOURCE_META[r].dark }}
                  />
                  <span className="truncate">{RESOURCE_META[r].label}</span>
                  <span className="text-[0.62rem] font-bold text-ink-faint">({hand[r]})</span>
                </span>
                <Stepper
                  value={offerGive[r]}
                  label={`Give ${RESOURCE_META[r].label}`}
                  max={hand[r]}
                  onChange={(delta) => changeOffer("give", r, delta)}
                />
                <Stepper
                  value={offerWant[r]}
                  label={`Want ${RESOURCE_META[r].label}`}
                  max={9}
                  onChange={(delta) => changeOffer("want", r, delta)}
                />
              </div>
            ))}
          </div>
          <div className="mt-2.5 flex flex-col gap-2 sm:flex-row sm:items-center">
            <select
              value={target}
              onChange={(event) => setTarget(event.target.value)}
              className="field h-10 flex-1 py-2 text-sm"
              aria-label="Offer to"
            >
              <option value="everyone">Offer to everyone</option>
              {otherPlayers.map(({ p, i }) => (
                <option key={p.id} value={i}>
                  Offer to {p.name}
                </option>
              ))}
            </select>
            <button
              type="button"
              className="btn btn-coral h-10 shrink-0 px-4 py-2 text-sm"
              disabled={!offerReady}
              onClick={submitOffer}
              data-testid="send-offer"
            >
              Send offer
            </button>
          </div>
          <p className="mt-2 text-xs font-semibold text-ink-faint">
            {offerReady
              ? `You give ${formatCounts(offerGive)} and want ${formatCounts(offerWant)} in return.`
              : "Add at least one card to each side. Offers last until accepted or your turn ends."}
          </p>
          {formError && <p className="mt-1.5 text-xs font-bold text-coral-deep">{formError}</p>}
        </section>
      )}

      {/* Open offers */}
      <section className="mt-3">
        <h3 className="flex items-center gap-2 text-sm font-extrabold text-ink">
          <Handshake className="h-4 w-4 text-gold-deep" /> Open offers
          <span className="rounded-full bg-ink/8 px-2 py-0.5 text-[0.62rem] font-extrabold text-ink-soft">
            {offerList.length}
          </span>
        </h3>
        {offerList.length === 0 ? (
          <p className="mt-2 rounded-xl border border-dashed border-ink/15 px-3 py-3 text-xs font-semibold text-ink-faint">
            No open offers. Deals appear here the instant the active player proposes one.
          </p>
        ) : (
          <div className="mt-2 space-y-2">
            {offerList.map((offer) => (
              <div
                key={offer.id}
                className="flex flex-wrap items-center gap-2 rounded-2xl border border-ink/10 bg-white/55 px-3 py-2.5"
              >
                <div className="min-w-0 flex-1">
                  <p className="text-xs font-extrabold text-ink">
                    {offer.fromName} → {offerTargetName(view, offer.target)}
                  </p>
                  <div className="mt-1 flex flex-wrap items-center gap-1.5 text-xs font-semibold text-ink-soft">
                    <span>gives</span>
                    <ResourcePips counts={offer.give} size="md" />
                    <span>wants</span>
                    <ResourcePips counts={offer.want} size="md" />
                  </div>
                </div>
                {offer.youCanAccept && (
                  <button
                    type="button"
                    className="btn btn-primary px-3.5 py-2 text-xs"
                    onClick={() => onAcceptOffer(offer.id)}
                    data-testid={`accept-offer-${offer.id}`}
                  >
                    <Check className="h-3.5 w-3.5" /> Accept
                  </button>
                )}
                {offer.youCanCancel && (
                  <button
                    type="button"
                    className="btn btn-paper px-3.5 py-2 text-xs"
                    onClick={() => onCancelOffer(offer.id)}
                  >
                    Withdraw
                  </button>
                )}
                {!offer.youCanAccept && !offer.youCanCancel && (
                  <span className="text-[0.65rem] font-extrabold uppercase tracking-wider text-ink-faint">
                    {offer.from === view.yourIndex
                      ? "Waiting for a taker"
                      : offer.target !== -1 && offer.target !== view.yourIndex
                        ? "Offered to someone else"
                        : "You can't cover this yet"}
                  </span>
                )}
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}

function Stepper({
  value,
  label,
  max,
  onChange,
}: {
  value: number;
  label: string;
  max: number;
  onChange: (delta: number) => void;
}) {
  return (
    <span className="flex w-24 items-center justify-center gap-1">
      <button
        type="button"
        aria-label={`Decrease ${label}`}
        disabled={value <= 0}
        onClick={() => onChange(-1)}
        className="grid h-7 w-7 place-items-center rounded-full border border-ink/15 bg-white text-ink transition hover:bg-ink/5 disabled:opacity-25"
      >
        <Minus className="h-3.5 w-3.5" />
      </button>
      <span className="w-5 text-center text-sm font-black tabular-nums text-ink">{value}</span>
      <button
        type="button"
        aria-label={`Increase ${label}`}
        disabled={value >= max}
        onClick={() => onChange(1)}
        className="grid h-7 w-7 place-items-center rounded-full border border-ink/15 bg-white text-ink transition hover:bg-ink/5 disabled:opacity-25"
      >
        <Plus className="h-3.5 w-3.5" />
      </button>
    </span>
  );
}

/* -------------------------------------------------------------------------- */
/*                               Open offers                                  */
/* -------------------------------------------------------------------------- */

interface OffersPanelProps {
  view: View;
  onAcceptOffer: (offerId: number) => void;
  onCancelOffer: (offerId: number) => void;
  className?: string;
}

/** Persistent quick-action panel for active domestic offers. */
export function OffersPanel({ view, onAcceptOffer, onCancelOffer, className }: OffersPanelProps) {
  const offers = view.tradeOffers;
  if (offers.length === 0) return null;
  return (
    <div
      className={cn(
        "panel-soft flex max-h-[38vh] flex-col gap-2 overflow-y-auto rounded-2xl p-2.5 shadow-panel",
        className,
      )}
      data-testid="offers-panel"
    >
      <div className="flex items-center justify-between px-1">
        <span className="eyebrow text-[0.6rem]">Open offers</span>
        <span className="rounded-full bg-white/10 px-2 py-0.5 text-[0.6rem] font-extrabold text-parchment/75">
          {offers.length}
        </span>
      </div>
      {offers.map((offer) => (
        <div key={offer.id} className="rounded-xl border border-white/10 bg-white/[0.07] p-2.5">
          <p className="text-xs font-extrabold text-cream">
            {offer.fromName} <span className="font-semibold text-parchment/55">offers</span>{" "}
            {offer.target !== -1 &&
            offer.target !== view.yourIndex &&
            offer.from !== view.yourIndex ? (
              <span className="font-semibold text-parchment/55">
                to {offerTargetName(view, offer.target)}
              </span>
            ) : null}
          </p>
          <div className="mt-1.5 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-[0.68rem] font-bold text-parchment/70">
            <ResourcePips counts={offer.give} />
            <ArrowRight className="h-3 w-3 text-parchment/40" />
            <ResourcePips counts={offer.want} />
          </div>
          <div className="mt-2 flex items-center gap-2">
            {offer.youCanAccept && (
              <button
                type="button"
                className="btn btn-primary flex-1 px-3 py-1.5 text-xs"
                onClick={() => onAcceptOffer(offer.id)}
              >
                <Check className="h-3.5 w-3.5" /> Accept
              </button>
            )}
            {offer.youCanCancel && (
              <button
                type="button"
                className="btn btn-secondary flex-1 px-3 py-1.5 text-xs"
                onClick={() => onCancelOffer(offer.id)}
              >
                Withdraw
              </button>
            )}
            {!offer.youCanAccept && !offer.youCanCancel && (
              <span className="text-[0.65rem] font-bold leading-snug text-parchment/45">
                {offer.from === view.yourIndex
                  ? "Waiting for someone to accept…"
                  : "You can't cover this offer right now."}
              </span>
            )}
          </div>
        </div>
      ))}
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                               Target picker                                */
/* -------------------------------------------------------------------------- */

interface TargetPickerProps {
  board: Board;
  targets: ActiveTargets;
  onPick: (kind: TargetKind, id: number) => void;
  onClose: () => void;
}

/** Accessible list of every legal target; mirrors exactly what glows on the board. */
export function TargetPicker({ board, targets, onPick, onClose }: TargetPickerProps) {
  const options = useMemo(
    () => targets.ids.map((id) => ({ id, label: targetLabel(board, targets.kind, id) })),
    [board, targets],
  );
  return (
    <div
      className="panel max-h-[min(56vh,28rem)] w-[min(92vw,24rem)] overflow-hidden rounded-[1.75rem] text-cream shadow-panel"
      data-testid="target-picker"
    >
      <div className="flex items-start justify-between gap-3 px-4 pb-2 pt-4">
        <div>
          <p className="eyebrow text-[0.6rem]">Pick a spot</p>
          <h2 className="mt-0.5 flex items-center gap-2 text-base font-extrabold">
            <ListChecks className="h-4 w-4 text-gold" /> Choose a {targets.label}
          </h2>
        </div>
        <button
          type="button"
          onClick={onClose}
          aria-label="Close target list"
          className="grid h-8 w-8 place-items-center rounded-full bg-white/8 text-parchment/75 hover:bg-white/15"
        >
          <X className="h-4 w-4" />
        </button>
      </div>
      <div className="max-h-[min(44vh,20rem)] space-y-1.5 overflow-y-auto px-3 pb-3">
        {options.map((option, index) => (
          <button
            key={`${targets.kind}-${option.id}`}
            type="button"
            data-testid="target-option"
            data-target-kind={targets.kind}
            data-target-id={option.id}
            onClick={() => onPick(targets.kind, option.id)}
            className="flex w-full items-center gap-2.5 rounded-xl border border-white/10 bg-white/[0.055] px-3 py-2.5 text-left text-xs font-bold text-parchment/85 transition hover:border-gold/50 hover:bg-gold/15 hover:text-cream"
          >
            <span className="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-gold/20 text-[0.65rem] font-black text-gold">
              {index + 1}
            </span>
            <span className="min-w-0 flex-1 leading-snug">{option.label}</span>
            <ArrowRight className="h-3.5 w-3.5 shrink-0 opacity-50" />
          </button>
        ))}
      </div>
    </div>
  );
}
