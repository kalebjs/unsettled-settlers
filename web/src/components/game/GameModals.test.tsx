import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { PlayerView } from "@/protocol/game.gen";
import { DiscardModal, StealModal, YearOfPlentyModal } from "./GameModals";

describe("DiscardModal", () => {
  it("enforces the exact discard count and reports the selected cards", () => {
    const onConfirm = vi.fn();
    render(
      <DiscardModal
        open
        owed={2}
        hand={{ brick: 2, lumber: 1, wool: 0, grain: 0, ore: 0 }}
        pending={false}
        onConfirm={onConfirm}
      />,
    );

    expect(screen.getByRole("heading", { name: "Discard 2 cards" })).toBeInTheDocument();
    const plusBrick = screen.getByRole("button", { name: "Discard one more Brick" });
    const minusBrick = screen.getByRole("button", { name: "Discard one fewer Brick" });
    const plusLumber = screen.getByRole("button", { name: "Discard one more Lumber" });
    expect(minusBrick).toBeDisabled();
    expect(plusLumber).toBeEnabled();

    // Before choosing enough cards the confirm button is disabled and tells the player how many remain.
    expect(screen.getByRole("button", { name: "Choose 2 more" })).toBeDisabled();

    fireEvent.click(plusBrick);
    expect(screen.getByRole("button", { name: "Choose 1 more" })).toBeDisabled();
    fireEvent.click(plusBrick);
    // After two bricks: cannot add a third (only two in hand and only two owed).
    expect(plusBrick).toBeDisabled();
    expect(plusLumber).toBeDisabled();
    expect(screen.getByRole("button", { name: "Discard 2 cards" })).toBeEnabled();

    // Stepping back down updates the total again.
    fireEvent.click(minusBrick);
    expect(screen.getByRole("button", { name: "Choose 1 more" })).toBeDisabled();
    fireEvent.click(plusLumber);
    fireEvent.click(screen.getByRole("button", { name: "Discard 2 cards" }));

    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(onConfirm).toHaveBeenCalledWith({ brick: 1, lumber: 1, wool: 0, grain: 0, ore: 0 });
  });

  it("disables confirm while a discard request is pending", () => {
    render(
      <DiscardModal
        open
        owed={1}
        hand={{ brick: 1, lumber: 0, wool: 0, grain: 0, ore: 0 }}
        pending
        onConfirm={vi.fn()}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Discard one more Brick" }));
    expect(screen.getByRole("button", { name: "Discard 1 card" })).toBeDisabled();
  });
});

describe("YearOfPlentyModal", () => {
  it("lets the player pick resources that remain in the bank and disables empty stacks", () => {
    const onPick = vi.fn();
    render(
      <YearOfPlentyModal
        open
        picksRemaining={2}
        bank={{ brick: 2, lumber: 0, wool: 0, grain: 0, ore: 1 }}
        pending={false}
        onPick={onPick}
      />,
    );

    expect(screen.getByText("2 picks remaining")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Lumber, 0 in hand" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Brick, 2 in hand" })).toBeEnabled();

    fireEvent.click(screen.getByRole("button", { name: "Brick, 2 in hand" }));
    expect(onPick).toHaveBeenCalledWith("brick");
    fireEvent.click(screen.getByRole("button", { name: "Ore, 1 in hand" }));
    expect(onPick).toHaveBeenCalledWith("ore");
  });

  it("shows the singular label when one pick remains and disables everything while pending", () => {
    render(
      <YearOfPlentyModal
        open
        picksRemaining={1}
        bank={{ brick: 2, lumber: 2, wool: 2, grain: 2, ore: 2 }}
        pending
        onPick={vi.fn()}
      />,
    );
    expect(screen.getByText("1 pick remaining")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Brick, 2 in hand" })).toBeDisabled();
  });
});

describe("StealModal", () => {
  it("reports the original seat index, not the row position", () => {
    const onPick = vi.fn();
    const player = (id: string, name: string, resourceCount: number) =>
      ({
        id,
        name,
        color: "cobalt",
        resourceCount,
        isYou: false,
      }) as unknown as PlayerView;
    render(
      <StealModal
        open
        targets={[player("p1", "Bob", 3), player("p2", "Cara", 2)]}
        indices={[1, 2]}
        pending={false}
        onPick={onPick}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: /Bob/ }));
    expect(onPick).toHaveBeenLastCalledWith(1);
    fireEvent.click(screen.getByRole("button", { name: /Cara/ }));
    expect(onPick).toHaveBeenLastCalledWith(2);
  });
});
