import { describe, expect, it } from "vitest";
import type { Board } from "@/protocol/board.gen";
import type { LegalView, PlayerView, View } from "@/protocol/game.gen";
import { validateDisplayName } from "./api";
import {
  activeTargets,
  COSTS,
  countsTotal,
  formatCode,
  formatCounts,
  hexLabel,
  normalizeCode,
  phaseInfo,
  targetLabel,
  vertexLabel,
} from "./game";

const EMPTY_LEGAL: LegalView = {
  settlementVertices: [],
  cityVertices: [],
  roadEdges: [],
  robberHexes: [],
  stealTargets: [],
  playableDevCards: [],
  rates: {},
  canRoll: false,
  canEndTurn: false,
  canBuyDev: false,
  oweDiscard: 0,
  picksRemaining: 0,
};

const BOARD: Board = {
  hexes: [
    {
      id: 0,
      q: 0,
      r: 0,
      x: 0,
      z: 0,
      terrain: "forest",
      number: 6,
      vertices: [],
      edges: [],
      neighbors: [],
    },
    {
      id: 1,
      q: 1,
      r: 0,
      x: 1,
      z: 0,
      terrain: "pasture",
      number: 8,
      vertices: [],
      edges: [],
      neighbors: [],
    },
    {
      id: 2,
      q: 2,
      r: 0,
      x: 2,
      z: 0,
      terrain: "desert",
      number: 0,
      vertices: [],
      edges: [],
      neighbors: [],
    },
  ],
  vertices: [
    { id: 0, x: 0, z: 0, hexes: [0, 1], edges: [] },
    { id: 1, x: 1, z: 0, hexes: [1, 2], edges: [] },
  ],
  edges: [
    { id: 0, a: 0, b: 1, hexes: [0, 1], coastal: false },
    { id: 1, a: 0, b: 1, hexes: [2], coastal: true, harbor: "2:1-ore" },
  ],
  desert: 2,
  seed: 1,
};

function player(index: number, name: string): PlayerView {
  return {
    id: `p${index}`,
    name,
    color: ["crimson", "cobalt", "amber"][index] as PlayerView["color"],
    victoryPoints: 2,
    publicVictoryPoints: 2,
    resourceCount: 0,
    resources: { brick: 0, lumber: 0, wool: 0, grain: 0, ore: 0 },
    devCardCount: 0,
    devCards: [],
    playedKnights: 0,
    roadsLeft: 13,
    settlementsLeft: 3,
    citiesLeft: 4,
    longestRoad: false,
    largestArmy: false,
    connected: true,
    isHost: index === 0,
    isYou: index === 0,
  };
}

function makeView(overrides: Partial<View> = {}, legal: Partial<LegalView> = {}): View {
  return {
    version: 3,
    phase: "action",
    turn: 2,
    current: 0,
    startPlayer: 0,
    setupIndex: 0,
    setupTotal: 6,
    yourIndex: 0,
    isYourTurn: true,
    dice: [3, 4],
    robberHex: 2,
    board: BOARD,
    players: [player(0, "Alice"), player(1, "Bob"), player(2, "Cara")],
    bank: { brick: 19, lumber: 19, wool: 19, grain: 19, ore: 19 },
    devDeckCount: 25,
    roads: [],
    settlements: [],
    cities: [],
    longestRoad: -1,
    largestArmy: -1,
    pendingDiscards: [0, 0, 0],
    picksRemaining: 0,
    roadsRemaining: 0,
    tradeOffers: [],
    winner: -1,
    log: [],
    legal: { ...EMPTY_LEGAL, ...legal },
    ...overrides,
  };
}

describe("invite codes", () => {
  it("normalizes separators, case and ambiguous characters away", () => {
    expect(normalizeCode("k7-2q")).toBe("K72Q");
    expect(normalizeCode(" k7 2q ")).toBe("K72Q");
    expect(normalizeCode("K7-2Q-extra")).toBe("K72Q");
    expect(normalizeCode("ab0i1l")).toBe("ABIL"); // 0 and 1 are dropped; letters stay for the server to validate
  });

  it("formats four-character codes as XX-XX", () => {
    expect(formatCode("k72q")).toBe("K7-2Q");
    expect(formatCode("ABC")).toBe("ABC");
    expect(formatCode("")).toBe("");
  });
});

describe("resource counts", () => {
  it("totals and formats counts in canonical order with correct plurals", () => {
    const counts = { brick: 2, lumber: 1, wool: 0, grain: 2, ore: 0 };
    expect(countsTotal(counts)).toBe(5);
    expect(formatCounts(counts)).toBe("2 bricks, 1 lumber, 2 grain");
    expect(formatCounts({ ...counts, brick: 1, grain: 0 })).toBe("1 brick, 1 lumber");
    expect(formatCounts(null)).toBe("nothing");
  });

  it("has the classic base-game costs", () => {
    expect(COSTS.road).toEqual({ brick: 1, lumber: 1, wool: 0, grain: 0, ore: 0 });
    expect(COSTS.settlement).toEqual({ brick: 1, lumber: 1, wool: 1, grain: 1, ore: 0 });
    expect(COSTS.city).toEqual({ brick: 0, lumber: 0, wool: 0, grain: 2, ore: 3 });
    expect(COSTS.dev).toEqual({ brick: 0, lumber: 0, wool: 1, grain: 1, ore: 1 });
  });
});

describe("display name validation", () => {
  it("accepts trimmed names and rejects empty, long or control-character names", () => {
    expect(validateDisplayName("  Maya  ")).toEqual({ ok: true, value: "Maya" });
    expect(validateDisplayName("").ok).toBe(false);
    expect(validateDisplayName("   ").ok).toBe(false);
    expect(validateDisplayName("x".repeat(25)).ok).toBe(false);
    expect(validateDisplayName("bad\nname").ok).toBe(false);
    expect(validateDisplayName("tab\tname").ok).toBe(false);
    expect(validateDisplayName("x".repeat(24)).ok).toBe(true);
  });
});

describe("activeTargets", () => {
  it("maps setup phases to highlighted settlements and roads", () => {
    const settle = activeTargets(
      makeView({ phase: "setup_settlement" }, { settlementVertices: [4, 9] }),
      null,
    );
    expect(settle).toEqual({
      kind: "vertex",
      ids: [4, 9],
      command: "place_settlement",
      label: "settlement",
    });

    const road = activeTargets(makeView({ phase: "setup_road" }, { roadEdges: [12, 15] }), null);
    expect(road).toEqual({ kind: "edge", ids: [12, 15], command: "place_road", label: "road" });
  });

  it("returns nothing when it is not the viewer's turn", () => {
    const offTurn = makeView(
      { phase: "setup_settlement", isYourTurn: false },
      { settlementVertices: [1, 2, 3] },
    );
    expect(activeTargets(offTurn, null)).toBeNull();
  });

  it("uses the chosen build mode during the action phase and checks resources implicitly", () => {
    const legal = { roadEdges: [1, 2], settlementVertices: [5], cityVertices: [7] };
    expect(activeTargets(makeView({}, legal), null)).toBeNull();
    expect(activeTargets(makeView({}, legal), "road")?.command).toBe("build_road");
    expect(activeTargets(makeView({}, legal), "settlement")?.command).toBe("build_settlement");
    expect(activeTargets(makeView({}, legal), "city")?.command).toBe("build_city");
    // Empty legal list means the option is not offered even if a mode is set.
    expect(
      activeTargets(makeView({}, { ...legal, settlementVertices: [] }), "settlement"),
    ).toBeNull();
  });

  it("offers all other hexes as robber destinations", () => {
    const targets = activeTargets(
      makeView({ phase: "move_robber" }, { robberHexes: [3, 4] }),
      null,
    );
    expect(targets).toEqual({
      kind: "hex",
      ids: [3, 4],
      command: "move_robber",
      label: "robber hex",
    });
  });
});

describe("phase prompts", () => {
  it("gives the active player an obvious next action", () => {
    expect(
      phaseInfo(makeView({ phase: "setup_settlement" }, { settlementVertices: [1] })).title,
    ).toBe("Place your first settlement");
    expect(phaseInfo(makeView({ phase: "roll" })).title).toBe("Your turn — roll the dice");
    expect(phaseInfo(makeView({ phase: "action" })).title).toBe("Trade and build");
    expect(phaseInfo(makeView({ phase: "move_robber" })).title).toBe("Move the robber");
    expect(
      phaseInfo(makeView({ phase: "discard", legal: { ...EMPTY_LEGAL, oweDiscard: 4 } })).title,
    ).toBe("Discard 4 cards");
  });

  it("explains who everyone is waiting for", () => {
    const view = makeView({ phase: "roll", current: 1, isYourTurn: false });
    const info = phaseInfo(view);
    expect(info.title).toBe("Waiting for Bob");
    expect(info.detail).toContain("about to roll");
    expect(phaseInfo(makeView({ phase: "action", current: 2, isYourTurn: false })).title).toBe(
      "Cara's turn",
    );
  });

  it("names the winner at game over", () => {
    const info = phaseInfo(makeView({ phase: "game_over", winner: 2, isYourTurn: false }));
    expect(info.title).toBe("Cara wins!");
    expect(info.tone).toBe("done");
  });
});

describe("board target labels", () => {
  it("labels hexes, intersections and paths including harbors", () => {
    expect(hexLabel(BOARD, 0)).toBe("Forest 6");
    expect(hexLabel(BOARD, 2)).toBe("Desert (desert)");
    expect(hexLabel(BOARD, 1)).toBe("Pasture 8");
    expect(vertexLabel(BOARD, 0)).toBe("Forest 6 · Pasture 8");
    expect(targetLabel(BOARD, "hex", 2)).toBe("Desert (desert)");
    expect(targetLabel(BOARD, "edge", 0)).toBe("Forest 6 ↔ Pasture 8");
    expect(targetLabel(BOARD, "edge", 1)).toBe("Harbor path — 2:1 ore harbor");
  });
});
