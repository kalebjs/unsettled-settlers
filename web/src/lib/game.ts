import type { Board } from "@/protocol/board.gen";
import type {
  DevCardKind,
  LegalView,
  Phase,
  PlayerView,
  Resource,
  ResourceCounts,
  View,
} from "@/protocol/game.gen";
import { RESOURCE_META, RESOURCES, TERRAIN_META } from "./theme";

export const EMPTY_COUNTS: ResourceCounts = { brick: 0, lumber: 0, wool: 0, grain: 0, ore: 0 };

export const COSTS: Record<"road" | "settlement" | "city" | "dev", ResourceCounts> = {
  road: { brick: 1, lumber: 1, wool: 0, grain: 0, ore: 0 },
  settlement: { brick: 1, lumber: 1, wool: 1, grain: 1, ore: 0 },
  city: { brick: 0, lumber: 0, wool: 0, grain: 2, ore: 3 },
  dev: { brick: 0, lumber: 0, wool: 1, grain: 1, ore: 1 },
};

export const DEV_META: Record<
  DevCardKind,
  { label: string; blurb: string; glyph: string; tint: string }
> = {
  knight: {
    label: "Knight",
    blurb: "Move the robber and steal one card.",
    glyph: "⚔",
    tint: "#b8574a",
  },
  road_building: {
    label: "Road Building",
    blurb: "Place two free roads.",
    glyph: "⛓",
    tint: "#c08a3a",
  },
  year_of_plenty: {
    label: "Year of Plenty",
    blurb: "Take any two resources from the bank.",
    glyph: "🌾",
    tint: "#4f8f68",
  },
  monopoly: {
    label: "Monopoly",
    blurb: "Take every copy of one resource from your rivals.",
    glyph: "♛",
    tint: "#6b4d7a",
  },
  victory_point: {
    label: "Victory Point",
    blurb: "Worth one hidden victory point. Keep it secret!",
    glyph: "★",
    tint: "#b98a2c",
  },
};

export function countsTotal(c: ResourceCounts | null | undefined): number {
  if (!c) return 0;
  return c.brick + c.lumber + c.wool + c.grain + c.ore;
}

export function countsEntries(
  c: ResourceCounts | null | undefined,
): { resource: Resource; count: number }[] {
  if (!c) return [];
  return RESOURCES.map((resource) => ({ resource, count: c[resource] })).filter((x) => x.count > 0);
}

export function formatCounts(c: ResourceCounts | null | undefined): string {
  const parts = countsEntries(c).map(({ resource, count }) => {
    const name = resource === "brick" ? "brick" : RESOURCE_META[resource].label.toLowerCase();
    return `${count} ${name}${resource === "brick" && count > 1 ? "s" : ""}`;
  });
  return parts.length ? parts.join(", ") : "nothing";
}

export function costParts(cost: ResourceCounts): { resource: Resource; count: number }[] {
  return countsEntries(cost);
}

export function normalizeCode(raw: string): string {
  return raw
    .toUpperCase()
    .split("")
    .filter((ch) => (ch >= "A" && ch <= "Z") || (ch >= "2" && ch <= "9"))
    .join("")
    .slice(0, 4);
}

export function formatCode(code: string): string {
  const normalized = normalizeCode(code);
  return normalized.length === 4 ? `${normalized.slice(0, 2)}-${normalized.slice(2)}` : normalized;
}

export function inviteUrl(code: string): string {
  return `${window.location.origin}/join/${formatCode(code)}`;
}

export function resourceCount(c: ResourceCounts | null | undefined, r: Resource): number {
  return c ? c[r] : 0;
}

export function withDelta(c: ResourceCounts, resource: Resource, delta: number): ResourceCounts {
  return { ...c, [resource]: Math.max(0, c[resource] + delta) };
}

export function hexLabel(board: Board, hexId: number): string {
  const hex = board.hexes[hexId];
  if (!hex) return `Hex ${hexId}`;
  const terrain = TERRAIN_META[hex.terrain]?.label ?? hex.terrain;
  return hex.number === 0 ? `${terrain} (desert)` : `${terrain} ${hex.number}`;
}

export function vertexLabel(board: Board, vertexId: number): string {
  const vertex = board.vertices[vertexId];
  if (!vertex) return `Intersection ${vertexId + 1}`;
  return vertex.hexes.map((h) => hexLabel(board, h)).join(" · ");
}

export function edgeLabel(board: Board, edgeId: number): string {
  const edge = board.edges[edgeId];
  if (!edge) return `Path ${edgeId + 1}`;
  if (edge.harbor) {
    const harbor =
      edge.harbor === "3:1" ? "3:1 harbor" : `${edge.harbor.replace("2:1-", "2:1 ")} harbor`;
    return `Harbor path — ${harbor}`;
  }
  return edge.hexes.map((h) => hexLabel(board, h)).join(" ↔ ");
}

export type TargetKind = "vertex" | "edge" | "hex";

export function targetLabel(board: Board, kind: TargetKind, id: number): string {
  if (kind === "vertex") return vertexLabel(board, id);
  if (kind === "edge") return edgeLabel(board, id);
  return hexLabel(board, id);
}

export type PlacementMode = "road" | "settlement" | "city";

export interface ActiveTargets {
  kind: TargetKind;
  ids: number[];
  /** Command type sent when a target is chosen directly on the board or list. */
  command:
    | "place_settlement"
    | "place_road"
    | "build_road"
    | "build_settlement"
    | "build_city"
    | "move_robber";
  label: string;
}

/**
 * activeTargets derives exactly which board targets are clickable from the
 * server's legal hints and the player's chosen build mode.
 */
export function activeTargets(view: View, mode: PlacementMode | null): ActiveTargets | null {
  const legal: LegalView = view.legal;
  switch (view.phase) {
    case "setup_settlement":
      if (!view.isYourTurn || legal.settlementVertices.length === 0) return null;
      return {
        kind: "vertex",
        ids: legal.settlementVertices,
        command: "place_settlement",
        label: "settlement",
      };
    case "setup_road":
      if (!view.isYourTurn || legal.roadEdges.length === 0) return null;
      return { kind: "edge", ids: legal.roadEdges, command: "place_road", label: "road" };
    case "road_building":
      if (!view.isYourTurn || legal.roadEdges.length === 0) return null;
      return { kind: "edge", ids: legal.roadEdges, command: "build_road", label: "free road" };
    case "move_robber":
      if (!view.isYourTurn || legal.robberHexes.length === 0) return null;
      return { kind: "hex", ids: legal.robberHexes, command: "move_robber", label: "robber hex" };
    case "action":
      if (!view.isYourTurn || mode === null) return null;
      if (mode === "road" && legal.roadEdges.length > 0) {
        return { kind: "edge", ids: legal.roadEdges, command: "build_road", label: "road" };
      }
      if (mode === "settlement" && legal.settlementVertices.length > 0) {
        return {
          kind: "vertex",
          ids: legal.settlementVertices,
          command: "build_settlement",
          label: "settlement",
        };
      }
      if (mode === "city" && legal.cityVertices.length > 0) {
        return { kind: "vertex", ids: legal.cityVertices, command: "build_city", label: "city" };
      }
      return null;
    default:
      return null;
  }
}

export function isPlacementPhase(phase: Phase): boolean {
  return (
    phase === "setup_settlement" ||
    phase === "setup_road" ||
    phase === "road_building" ||
    phase === "move_robber"
  );
}

export interface PhaseInfo {
  title: string;
  detail: string;
  tone: "you" | "wait" | "danger" | "done";
}

export function phaseInfo(view: View): PhaseInfo {
  const current = view.players[view.current];
  const currentName = current?.name ?? "Someone";
  const setupRoundTwo = view.setupIndex >= view.players.length;

  switch (view.phase) {
    case "setup_settlement":
      if (view.isYourTurn) {
        return {
          title: setupRoundTwo ? "Place your second settlement" : "Place your first settlement",
          detail: setupRoundTwo
            ? "Pick a highlighted intersection. You'll receive its starting resources."
            : "Pick a highlighted intersection, two spots away from every other settlement.",
          tone: "you",
        };
      }
      return {
        title: `Waiting for ${currentName}`,
        detail: `${currentName} is placing their ${setupRoundTwo ? "second" : "first"} settlement.`,
        tone: "wait",
      };
    case "setup_road":
      if (view.isYourTurn) {
        return {
          title: "Place a road beside your settlement",
          detail: "Pick a glowing path that touches the settlement you just placed.",
          tone: "you",
        };
      }
      return {
        title: `Waiting for ${currentName}`,
        detail: `${currentName} is placing a road.`,
        tone: "wait",
      };
    case "discard": {
      const owing = view.pendingDiscards
        .map((owed, idx) => ({ owed, name: view.players[idx]?.name ?? "Someone" }))
        .filter((x) => x.owed > 0);
      if (view.legal.oweDiscard > 0) {
        return {
          title: `Discard ${view.legal.oweDiscard} card${view.legal.oweDiscard === 1 ? "" : "s"}`,
          detail: "You hold more than seven resource cards. Choose which to return to the bank.",
          tone: "danger",
        };
      }
      return {
        title: "Waiting for discards",
        detail: `${owing.map((x) => x.name).join(" and ")} ${owing.length === 1 ? "is" : "are"} discarding down to seven cards.`,
        tone: "wait",
      };
    }
    case "move_robber":
      if (view.isYourTurn) {
        return {
          title: "Move the robber",
          detail: "Pick any highlighted hex except the one where the robber currently stands.",
          tone: "danger",
        };
      }
      return {
        title: `Waiting for ${currentName}`,
        detail: `${currentName} is moving the robber.`,
        tone: "wait",
      };
    case "steal":
      if (view.isYourTurn) {
        return {
          title: "Choose someone to steal from",
          detail: "Pick a rival with a settlement or city beside the robber.",
          tone: "danger",
        };
      }
      return {
        title: `Waiting for ${currentName}`,
        detail: `${currentName} is choosing who to steal from.`,
        tone: "wait",
      };
    case "roll":
      if (view.isYourTurn) {
        return {
          title: "Your turn — roll the dice",
          detail: "You may play a development card before rolling if you like.",
          tone: "you",
        };
      }
      return {
        title: `Waiting for ${currentName}`,
        detail: `${currentName} is about to roll the dice.`,
        tone: "wait",
      };
    case "action":
      if (view.isYourTurn) {
        return {
          title: "Trade and build",
          detail: "Build, trade, play a development card — then end your turn when you're ready.",
          tone: "you",
        };
      }
      return {
        title: `${currentName}'s turn`,
        detail: `${currentName} is trading and building. Open offers can be accepted right away.`,
        tone: "wait",
      };
    case "road_building":
      if (view.isYourTurn) {
        return {
          title: "Road Building — place a free road",
          detail: `${view.roadsRemaining} free road${view.roadsRemaining === 1 ? "" : "s"} remaining. They cost no resources.`,
          tone: "you",
        };
      }
      return {
        title: `Waiting for ${currentName}`,
        detail: `${currentName} is placing free roads.`,
        tone: "wait",
      };
    case "year_of_plenty":
      if (view.isYourTurn) {
        return {
          title: `Take ${view.picksRemaining} resource${view.picksRemaining === 1 ? "" : "s"}`,
          detail: "Year of Plenty lets you choose any resources still available in the bank.",
          tone: "you",
        };
      }
      return {
        title: `Waiting for ${currentName}`,
        detail: `${currentName} is choosing resources from the bank.`,
        tone: "wait",
      };
    case "game_over": {
      const winner = view.players[view.winner];
      return {
        title: `${winner?.name ?? "Someone"} wins!`,
        detail: "Three cheers for the finest settler on the island.",
        tone: "done",
      };
    }
    default:
      return { title: "Unsettled Settlers", detail: "", tone: "wait" };
  }
}

export function playerByIndex(view: View, index: number): PlayerView | undefined {
  return view.players[index];
}

export function canAfford(hand: ResourceCounts | undefined, cost: ResourceCounts): boolean {
  if (!hand) return false;
  return RESOURCES.every((r) => hand[r] >= cost[r]);
}

export function offerTargetName(view: View, target: number): string {
  if (target === -1) return "everyone";
  return view.players[target]?.name ?? "someone";
}

export function phaseNeedsBoard(phase: Phase): boolean {
  return (
    phase === "setup_settlement" ||
    phase === "setup_road" ||
    phase === "move_robber" ||
    phase === "road_building" ||
    phase === "action"
  );
}

export { RESOURCES };
