import {
  Anchor,
  Coins,
  Crown,
  Dices,
  Hammer,
  Handshake,
  Navigation,
  ScrollText,
  Target,
  Trophy,
} from "lucide-react";
import { COSTS, DEV_META } from "@/lib/game";
import { Modal } from "./Modal";
import { ResourcePips } from "./Resources";

interface HowToPlayModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

const BUILD_ROWS = [
  {
    key: "road" as const,
    name: "Road",
    icon: Navigation,
    note: "Connects along paths; 0 VP on its own.",
  },
  {
    key: "settlement" as const,
    name: "Settlement",
    icon: Target,
    note: "Worth 1 VP and produces 1 resource.",
  },
  {
    key: "city" as const,
    name: "City",
    icon: Crown,
    note: "Upgrade worth 2 VP; produces 2 resources.",
  },
  {
    key: "dev" as const,
    name: "Development card",
    icon: ScrollText,
    note: "Knight, progress or hidden victory point.",
  },
];

/** Original, plain-language rule summary — enough to play a first game. */
export function HowToPlayModal({ open, onOpenChange }: HowToPlayModalProps) {
  return (
    <Modal
      open={open}
      onOpenChange={onOpenChange}
      title="How to play"
      description="Settle the island, gather resources, and be first to 10 victory points on your turn."
      size="lg"
    >
      <div className="space-y-5 text-ink">
        <section className="grid gap-3 sm:grid-cols-2">
          <div className="rounded-2xl bg-ink/[0.055] p-4">
            <h3 className="flex items-center gap-2 text-sm font-extrabold uppercase tracking-wider text-ink-soft">
              <Dices className="h-4 w-4 text-coral" /> Your turn
            </h3>
            <ol className="mt-2 space-y-1.5 text-sm font-medium leading-relaxed text-ink-soft">
              <li>
                <b className="text-ink">1. Roll.</b> Everyone collects from hexes matching the roll
                — except the robber's hex.
              </li>
              <li>
                <b className="text-ink">2. Trade.</b> Swap with the bank at 4:1, 3:1 or 2:1 harbors,
                or offer deals to rivals.
              </li>
              <li>
                <b className="text-ink">3. Build.</b> Roads, settlements, cities and development
                cards. Then end your turn.
              </li>
            </ol>
          </div>
          <div className="rounded-2xl bg-coral/10 p-4">
            <h3 className="flex items-center gap-2 text-sm font-extrabold uppercase tracking-wider text-coral-deep">
              <Target className="h-4 w-4" /> When a 7 is rolled
            </h3>
            <p className="mt-2 text-sm font-medium leading-relaxed text-ink-soft">
              Anyone holding more than 7 resource cards discards half (rounded down). The roller
              moves the robber to a different hex and steals one card from a rival beside it. The
              robber blocks production on its hex.
            </p>
          </div>
        </section>

        <section>
          <h3 className="flex items-center gap-2 text-sm font-extrabold uppercase tracking-wider text-ink-soft">
            <Hammer className="h-4 w-4 text-gold-deep" /> Building costs
          </h3>
          <div className="mt-2 divide-y divide-ink/10 overflow-hidden rounded-2xl border border-ink/10 bg-white/45">
            {BUILD_ROWS.map(({ key, name, icon: Icon, note }) => (
              <div
                key={key}
                className="flex flex-wrap items-center gap-x-3 gap-y-1.5 px-3.5 py-2.5"
              >
                <span className="flex w-36 items-center gap-2 text-sm font-extrabold">
                  <Icon className="h-4 w-4 text-ink-faint" /> {name}
                </span>
                <span className="rounded-lg bg-ink/85 px-2 py-1">
                  <ResourcePips counts={COSTS[key]} />
                </span>
                <span className="min-w-0 flex-1 text-xs font-medium text-ink-faint">{note}</span>
              </div>
            ))}
          </div>
        </section>

        <section className="grid gap-3 sm:grid-cols-2">
          <div className="rounded-2xl border border-ink/10 bg-white/45 p-4">
            <h3 className="flex items-center gap-2 text-sm font-extrabold">
              <Trophy className="h-4 w-4 text-gold-deep" /> Victory points
            </h3>
            <ul className="mt-2 space-y-1 text-sm font-medium text-ink-soft">
              <li>
                Settlement <b className="text-ink">1</b> · City <b className="text-ink">2</b> ·
                Hidden VP card <b className="text-ink">1</b>
              </li>
              <li>
                Longest Road (5+ roads) <b className="text-ink">2</b>
              </li>
              <li>
                Largest Army (3+ knights) <b className="text-ink">2</b>
              </li>
              <li className="pt-1 text-ink-faint">
                Ties keep the current holder. First to 10 on their own turn wins.
              </li>
            </ul>
          </div>
          <div className="rounded-2xl border border-ink/10 bg-white/45 p-4">
            <h3 className="flex items-center gap-2 text-sm font-extrabold">
              <Coins className="h-4 w-4 text-gold-deep" /> Setup & harbors
            </h3>
            <p className="mt-2 text-sm font-medium leading-relaxed text-ink-soft">
              Place two settlements and two roads in snake order. Your second settlement gives you
              its starting resources. A settlement or city beside a harbor unlocks its trade rate:
            </p>
            <p className="mt-2 flex items-center gap-3 text-sm font-bold text-ink">
              <span className="inline-flex items-center gap-1">
                <Anchor className="h-4 w-4" /> 3:1 any
              </span>
              <span>·</span>
              <span>2:1 matching resource</span>
            </p>
          </div>
        </section>

        <section>
          <h3 className="flex items-center gap-2 text-sm font-extrabold uppercase tracking-wider text-ink-soft">
            <ScrollText className="h-4 w-4 text-gold-deep" /> Development cards
          </h3>
          <div className="mt-2 grid gap-2 sm:grid-cols-2">
            {Object.entries(DEV_META).map(([kind, meta]) => (
              <div key={kind} className="flex items-start gap-2.5 rounded-xl bg-white/45 px-3 py-2">
                <span
                  className="mt-0.5 grid h-7 w-7 shrink-0 place-items-center rounded-lg text-sm font-black text-white"
                  style={{ backgroundColor: meta.tint }}
                >
                  {meta.glyph}
                </span>
                <p className="text-sm font-medium leading-snug text-ink-soft">
                  <b className="text-ink">{meta.label}.</b> {meta.blurb}
                </p>
              </div>
            ))}
          </div>
          <p className="mt-2 text-xs font-medium leading-relaxed text-ink-faint">
            Play one development card per turn, and never one you bought that same turn (victory
            point cards are simply revealed when they bring you to 10).
          </p>
        </section>

        <section className="rounded-2xl bg-sea p-4 text-parchment">
          <h3 className="flex items-center gap-2 text-sm font-extrabold uppercase tracking-wider text-foam">
            <Handshake className="h-4 w-4" /> Playing with the table
          </h3>
          <ul className="mt-2 grid gap-1.5 text-sm font-medium text-parchment/85 sm:grid-cols-2">
            <li>Drag to orbit the island; scroll or pinch to zoom.</li>
            <li>Tap glowing spots to place pieces. Hover to preview.</li>
            <li>
              Prefer tapping a list? Use <b className="text-cream">Choose from list</b>.
            </li>
            <li>
              Offers from the active player appear on the right — or above your hand on a phone.
            </li>
          </ul>
        </section>
      </div>
    </Modal>
  );
}
