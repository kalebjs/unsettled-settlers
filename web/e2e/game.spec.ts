import { expect, test } from "@playwright/test";
import {
  createTable,
  currentTitles,
  driveSetup,
  expectNoHorizontalOverflow,
  formatCode,
  joinTable,
  MOBILE,
  newPlayer,
  type Player,
  promptTitle,
  rollAndResolve,
  trackRoom,
  waitForPrompt,
  waitForRoller,
} from "./helpers";

test.describe("Unsettled Settlers", () => {
  test("landing, invites, lobby, color choice and a real opening turn", async ({ browser }) => {
    const alice = await newPlayer(browser, "Alice");
    const bob = await newPlayer(browser, "Bob");
    const cara = await newPlayer(browser, "Cara");
    const players: Player[] = [alice, bob, cara];
    const trackers = new Map(players.map((player) => [player.page, trackRoom(player.page)]));

    // Landing hero and rules modal.
    await alice.page.goto("/");
    await expect(alice.page.getByRole("heading", { level: 1 })).toContainText("Claim your corner");
    await expect(alice.page.getByText("A handcrafted 3D tabletop")).toBeVisible();
    await alice.page.getByRole("button", { name: "How to play" }).click();
    const rules = alice.page.getByRole("dialog", { name: "How to play" });
    await expect(rules).toBeVisible();
    await expect(rules).toContainText("Building costs");
    await expect(rules).toContainText("Longest Road");
    await rules.getByRole("button", { name: "Close" }).click();
    await expect(rules).toBeHidden();

    const code = await createTable(alice);
    expect(code).toMatch(/^[A-Z0-9]{4}$/);
    const displayCode = formatCode(code);
    await expect(alice.page.getByTestId("lobby-code")).toHaveText(displayCode);
    await expect(alice.page.getByTestId("invite-url")).toContainText(`/join/${displayCode}`);
    await expect(alice.page.getByRole("button", { name: "Start game" })).toBeDisabled();

    // Two friends open the invite link on their own devices (separate contexts).
    await joinTable(bob, code);
    await joinTable(cara, code);

    await expect(alice.page.getByTestId("seat-Bob")).toContainText("Bob");
    await expect(alice.page.getByTestId("seat-Cara")).toContainText("Cara");
    await expect(alice.page.getByTestId("seat-Bob")).toContainText("Here");
    await expect(alice.page.getByTestId("seat-Cara")).toContainText("Here");
    await expect(bob.page.getByText("Waiting for Alice to start")).toBeVisible();
    await expect(alice.page.getByRole("button", { name: "Start game" })).toBeEnabled();

    // Host picks a free color; Bob sees it update live and cannot steal it.
    await alice.page.getByRole("button", { name: "Choose Ivory" }).click();
    await expect(alice.page.getByTestId("seat-Alice")).toContainText("Ivory pieces");
    await expect(bob.page.getByTestId("seat-Alice")).toContainText("Ivory pieces");
    await expect(bob.page.getByRole("button", { name: "Ivory (taken)" })).toBeDisabled();
    await expect(cara.page.getByTestId("seat-Alice")).toContainText("Ivory pieces");

    // Start the game.
    await alice.page.getByRole("button", { name: "Start game" }).click();
    for (const player of players) {
      await expect(player.page.getByTestId("phase-prompt")).toBeVisible();
      await expect(player.page.locator("canvas")).toBeVisible();
    }
    await expect(alice.page.getByTestId("player-rail")).toContainText("Alice");
    await expect(alice.page.getByTestId("player-rail")).toContainText("Bob");
    await expect(alice.page.getByTestId("player-rail")).toContainText("Cara");

    // Full snake setup: the first settlement is placed by clicking the real 3D
    // canvas at a projected hit target; the rest use the accessible target list.
    const placements = await driveSetup(players, trackers);
    expect(placements).toBe(12);

    // Opening roll, resolving a seven if it comes up.
    const roller = await rollAndResolve(players);
    await waitForPrompt(roller.page, /^Trade and build/);
    await expect(roller.page.getByTestId("end-turn-button")).toBeVisible();
    await expect(
      roller.page.getByTestId("player-rail").getByTestId(`player-${roller.name}`),
    ).toHaveAttribute("data-active", "true");

    // Action log records the roll.
    await roller.page.getByRole("button", { name: "Action log" }).click();
    const log = roller.page.getByRole("dialog", { name: "Table talk" });
    await expect(log).toContainText(/rolled \d/);
    await log.getByRole("button", { name: "Close" }).click();
    await expect(log).toBeHidden();

    // Development, build and trade drawers all open and close cleanly.
    await roller.page.getByTestId("dock-dev").click();
    await expect(roller.page.getByRole("heading", { name: "Your cards" })).toBeVisible();
    await expect(roller.page.getByTestId("buy-dev")).toBeVisible();
    await roller.page.getByRole("button", { name: "Close development cards" }).click();

    await roller.page.getByTestId("dock-build").click();
    await expect(roller.page.getByRole("heading", { name: "What are we building?" })).toBeVisible();
    await roller.page.getByRole("button", { name: "Close build menu" }).click();

    await roller.page.getByTestId("dock-trade").click();
    await expect(roller.page.getByRole("heading", { name: "Trade", exact: true })).toBeVisible();
    await expect(roller.page.getByText("Bank & harbors")).toBeVisible();

    // Create a real domestic offer through the steppers, close the drawer,
    // check the persistent offers panel, then withdraw it.
    const incGive = roller.page.getByRole("button", { name: /^Increase Give / });
    let gave = false;
    for (let i = 0; i < (await incGive.count()); i++) {
      if (await incGive.nth(i).isEnabled()) {
        await incGive.nth(i).click();
        gave = true;
        break;
      }
    }
    expect(gave, "active player should hold at least one resource after setup").toBe(true);
    const incWant = roller.page.getByRole("button", { name: /^Increase Want / });
    await incWant.first().click();
    await roller.page.getByTestId("send-offer").click();
    await roller.page.getByRole("button", { name: "Close trade panel" }).click();
    const offers = roller.page.getByTestId("offers-panel");
    await expect(offers).toBeVisible();
    await expect(offers).toContainText("Open offers");
    await offers.getByRole("button", { name: "Withdraw" }).click();
    await expect(offers).toBeHidden();

    // End the turn; the next player in seat order gets the roll prompt.
    await roller.page.getByTestId("end-turn-button").click();
    const nextRoller = await waitForRoller(players);
    expect(nextRoller.name).not.toBe(roller.name);
    await waitForPrompt(roller.page, /Waiting for/);

    // Bob refreshes his browser: cookie session restores his seat and the live game.
    await bob.page.reload({ waitUntil: "domcontentloaded" });
    await expect(bob.page.getByTestId("phase-prompt")).toBeVisible({ timeout: 15_000 });
    await expect(bob.page.getByTestId("player-rail").getByTestId("player-Bob")).toContainText(
      "You",
    );
    await expect(bob.page.getByRole("heading", { name: "Grab a seat first." })).toHaveCount(0);
    const titleAfterReload = await promptTitle(bob.page);
    expect(titleAfterReload.length).toBeGreaterThan(0);
    // Somebody is live and the board is still rendered.
    await expect(bob.page.locator("canvas")).toBeVisible();

    for (const player of [alice, bob, cara]) await player.context.close();
  });

  test("direct game link without a seat and invalid invite codes are handled kindly", async ({
    browser,
  }) => {
    const host = await newPlayer(browser, "Alice");
    const code = await createTable(host);

    // A device with no session that opens a game URL is invited to grab a seat first.
    const stranger = await newPlayer(browser, "Dana");
    await stranger.page.goto(`/game/${code}`);
    await expect(stranger.page.getByRole("heading", { name: "Grab a seat first." })).toBeVisible();
    await stranger.page.getByRole("link", { name: "Join table" }).click();
    await expect(stranger.page.getByRole("heading", { name: "Pull up a chair." })).toBeVisible();
    await stranger.page.getByLabel("What should we call you?").fill("Dana");
    await stranger.page.getByRole("button", { name: "Take a seat" }).click();
    await stranger.page.waitForURL(/\/game\/[A-Z0-9]{4}/);
    await expect(stranger.page.getByTestId("seat-Dana")).toBeVisible();
    await expect(host.page.getByTestId("seat-Dana")).toBeVisible();

    // A well-formed code that doesn't exist gets a clear, friendly explanation.
    const lost = await newPlayer(browser, "Lost");
    await lost.page.goto("/join/ZZ-ZZ");
    await expect(
      lost.page.getByRole("heading", { name: "That invite code doesn't match an open table." }),
    ).toBeVisible();
    await lost.page.getByRole("link", { name: "Back home" }).click();
    await expect(lost.page.getByRole("heading", { level: 1 })).toContainText("Claim your corner");

    // A malformed code is caught before any request is made.
    await lost.page.goto("/join/ABC");
    await expect(
      lost.page.getByRole("heading", { name: "That code looks a little short." }),
    ).toBeVisible();

    for (const player of [host, stranger, lost]) await player.context.close();
  });

  test("lobby rejects duplicate names and a full table", async ({ browser }) => {
    const alice = await newPlayer(browser, "Alice");
    const code = await createTable(alice);

    // Duplicate display names are refused at the invite screen.
    const impostor = await newPlayer(browser, "alice");
    await impostor.page.goto(`/join/${formatCode(code)}`);
    await impostor.page.getByLabel("What should we call you?").fill("alice");
    await impostor.page.getByRole("button", { name: "Take a seat" }).click();
    await expect(impostor.page.getByRole("alert")).toContainText("already using that name");

    // Fill all four seats, then verify a fifth player sees a full-table message.
    const guests: Player[] = [];
    for (const name of ["Bob", "Cara", "Dave"]) {
      const guest = await newPlayer(browser, name);
      await joinTable(guest, code);
      guests.push(guest);
    }
    await expect(alice.page.getByTestId("seat-Dave")).toBeVisible();
    const eve = await newPlayer(browser, "Eve");
    await eve.page.goto(`/join/${formatCode(code)}`);
    await expect(
      eve.page.getByRole("heading", { name: "This table is already full." }),
    ).toBeVisible();
    await expect(eve.page.getByRole("link", { name: "Open your own table" })).toBeVisible();

    for (const player of [alice, impostor, eve, ...guests]) await player.context.close();
  });

  test("mobile layout: touch list placement, compact hand and players sheet", async ({
    browser,
  }) => {
    const alice = await newPlayer(browser, "Alice", MOBILE, true);
    const bob = await newPlayer(browser, "Bob");
    const cara = await newPlayer(browser, "Cara");
    const players: Player[] = [alice, bob, cara];

    const code = await createTable(alice);
    await joinTable(bob, code);
    await joinTable(cara, code);
    await expect(alice.page.getByTestId("seat-Cara")).toBeVisible();
    await alice.page.getByRole("button", { name: "Start game" }).click();

    for (const player of players)
      await expect(player.page.getByTestId("phase-prompt")).toBeVisible();

    // Mobile HUD: compact hand above the dock, no desktop player rail, no horizontal overflow.
    await expect(alice.page.getByTestId("hand-compact")).toBeVisible();
    await expect(alice.page.getByTestId("hand-desktop")).toBeHidden();
    await expect(alice.page.getByTestId("player-rail")).toBeHidden();
    await expectNoHorizontalOverflow(alice.page);

    // Setup works entirely through the mobile target list.
    const placements = await driveSetup(players);
    expect(placements).toBe(12);
    await expect(alice.page.getByTestId("phase-prompt")).toBeVisible();
    await expectNoHorizontalOverflow(alice.page);

    // Players sheet opens from the header and lists the table.
    await alice.page.getByRole("button", { name: "Players" }).click();
    const sheet = alice.page.getByRole("dialog", { name: "Around the table" });
    await expect(sheet).toBeVisible();
    await expect(sheet).toContainText("Alice");
    await expect(sheet).toContainText("Bob");
    await expect(sheet).toContainText("Cara");
    await sheet.getByRole("button", { name: "Close" }).click();
    await expect(sheet).toBeHidden();

    // If it's Alice's turn to roll, her big Roll button is on screen and tappable.
    const roller = await waitForRoller(players);
    if (roller.name === "Alice") {
      await expect(alice.page.getByTestId("roll-button")).toBeInViewport();
    }
    const titles = await currentTitles(players);
    expect(titles.some((t) => /roll the dice/.test(t))).toBe(true);

    for (const player of players) await player.context.close();
  });
});
