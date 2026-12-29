import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { View } from "@/protocol/game.gen";
import { PromptBanner } from "./GameHud";

const view = {
  version: 5,
  phase: "action",
  turn: 3,
  current: 0,
  startPlayer: 0,
  setupIndex: 6,
  setupTotal: 6,
  yourIndex: 0,
  isYourTurn: true,
  dice: [4, 5],
  robberHex: 0,
  players: [{ id: "p0", name: "Alice" }],
  bank: { brick: 19, lumber: 19, wool: 19, grain: 19, ore: 19 },
  devDeckCount: 20,
  roads: [],
  settlements: [],
  cities: [],
  longestRoad: -1,
  largestArmy: -1,
  pendingDiscards: [0],
  picksRemaining: 0,
  roadsRemaining: 0,
  tradeOffers: [],
  winner: -1,
  log: [],
  legal: {
    settlementVertices: [1, 2],
    cityVertices: [],
    roadEdges: [],
    robberHexes: [],
    stealTargets: [],
    playableDevCards: [],
    rates: {},
    canRoll: false,
    canEndTurn: true,
    canBuyDev: false,
    oweDiscard: 0,
    picksRemaining: 0,
  },
} as unknown as View;

describe("PromptBanner", () => {
  it("tells the active player what to do and offers list-based placement", () => {
    const onToggleList = vi.fn();
    const onCancelMode = vi.fn();
    render(
      <PromptBanner
        view={view}
        targets={{ kind: "vertex", ids: [1, 2], command: "build_settlement", label: "settlement" }}
        listOpen={false}
        hasMode
        online
        onToggleList={onToggleList}
        onCancelMode={onCancelMode}
      />,
    );

    expect(screen.getByTestId("prompt-title")).toHaveTextContent("Trade and build");
    expect(screen.getByText(/Build, trade, play a development card/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Choose from list" }));
    expect(onToggleList).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Cancel placement" }));
    expect(onCancelMode).toHaveBeenCalledTimes(1);
  });

  it("hides target actions while offline and shows Hide list when open", () => {
    const onToggleList = vi.fn();
    const { rerender } = render(
      <PromptBanner
        view={view}
        targets={{ kind: "vertex", ids: [1], command: "build_settlement", label: "settlement" }}
        listOpen={false}
        hasMode={false}
        online={false}
        onToggleList={onToggleList}
        onCancelMode={vi.fn()}
      />,
    );
    expect(screen.queryByRole("button", { name: "Choose from list" })).not.toBeInTheDocument();

    rerender(
      <PromptBanner
        view={view}
        targets={{ kind: "vertex", ids: [1], command: "build_settlement", label: "settlement" }}
        listOpen
        hasMode={false}
        online
        onToggleList={onToggleList}
        onCancelMode={vi.fn()}
      />,
    );
    expect(screen.getByRole("button", { name: "Hide list" })).toBeInTheDocument();
  });

  it("shows who the table is waiting for", () => {
    const waiting = {
      ...view,
      current: 1,
      isYourTurn: false,
      players: [
        { id: "p0", name: "Alice" },
        { id: "p1", name: "Bob" },
      ],
      phase: "roll",
    } as unknown as View;
    render(
      <PromptBanner
        view={waiting}
        targets={null}
        listOpen={false}
        hasMode={false}
        online
        onToggleList={vi.fn()}
        onCancelMode={vi.fn()}
      />,
    );
    expect(screen.getByTestId("prompt-title")).toHaveTextContent("Waiting for Bob");
  });
});
