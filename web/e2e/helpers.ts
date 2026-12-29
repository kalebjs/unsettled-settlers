import { type Browser, type BrowserContext, expect, type Page } from "@playwright/test";
import { PerspectiveCamera, Vector3 } from "three";
import type { View } from "../src/protocol/game.gen";
import type { RoomView } from "../src/protocol/room.gen";

export interface Player {
  name: string;
  page: Page;
  context: BrowserContext;
}

export const DESKTOP = { width: 1440, height: 900 };
export const MOBILE = { width: 390, height: 844 };

/** Camera home for the desktop game scene (kept in sync with BoardScene.tsx). */
const CAMERA_HOME = { pos: [0, 13.9, 15.7] as const, target: [0, 0, 0.82] as const, fov: 34 };

export interface RoomTracker {
  current: () => RoomView | null;
}

/**
 * Taps the live WebSocket stream for a page so tests can inspect the exact
 * server view (for example to project a legal 3D board target onto the canvas).
 */
export function trackRoom(page: Page): RoomTracker {
  let latest: RoomView | null = null;
  page.on("websocket", (socket) => {
    socket.on("framereceived", (frame) => {
      if (typeof frame.payload !== "string") return;
      try {
        const message = JSON.parse(frame.payload) as { type?: string; room?: RoomView };
        if ((message.type === "room" || message.type === "error") && message.room?.game) {
          latest = message.room;
        }
      } catch {
        // Ignore non-JSON frames (there should be none).
      }
    });
  });
  return { current: () => latest };
}

/**
 * Projects an invisible hit proxy for a legal board target (same geometry as
 * BoardScene.tsx) to CSS pixels, so a test can click the real 3D canvas.
 */
export function projectTarget(
  view: View,
  kind: "vertex" | "edge" | "hex",
  id: number,
  viewport = DESKTOP,
): { x: number; y: number } | null {
  const board = view.board;
  if (!board) return null;
  let point: Vector3;
  if (kind === "vertex") {
    const vertex = board.vertices[id];
    if (!vertex) return null;
    point = new Vector3(vertex.x, 0.33 + 0.55, vertex.z);
  } else if (kind === "edge") {
    const edge = board.edges[id];
    if (!edge) return null;
    const a = board.vertices[edge.a];
    const b = board.vertices[edge.b];
    if (!a || !b) return null;
    point = new Vector3((a.x + b.x) / 2, 0.33 + 0.62, (a.z + b.z) / 2);
  } else {
    const hex = board.hexes[id];
    if (!hex) return null;
    point = new Vector3(hex.x, 0.33 + 0.72, hex.z);
  }
  const camera = new PerspectiveCamera(CAMERA_HOME.fov, viewport.width / viewport.height, 0.1, 90);
  camera.position.set(...CAMERA_HOME.pos);
  camera.lookAt(...CAMERA_HOME.target);
  camera.updateMatrixWorld();
  camera.updateProjectionMatrix();
  point.project(camera);
  return {
    x: ((point.x + 1) / 2) * viewport.width,
    y: ((1 - point.y) / 2) * viewport.height,
  };
}

export function formatCode(code: string): string {
  const raw = code.replace(/[^A-Z0-9]/g, "").toUpperCase();
  return raw.length === 4 ? `${raw.slice(0, 2)}-${raw.slice(2)}` : raw;
}

export async function newPlayer(
  browser: Browser,
  name: string,
  viewport: { width: number; height: number } = DESKTOP,
  mobile = false,
): Promise<Player> {
  const context = await browser.newContext({
    viewport,
    ...(mobile ? { hasTouch: true, isMobile: true } : {}),
  });
  const page = await context.newPage();
  return { name, page, context };
}

/** Host creates a table from the landing page and returns the raw 6-char code. */
export async function createTable(host: Player): Promise<string> {
  await host.page.goto("/");
  await expect(host.page.getByRole("heading", { level: 1 })).toContainText("Claim your corner");
  await host.page.getByLabel("Your name").fill(host.name);
  await host.page.getByRole("button", { name: "Create a table" }).click();
  await host.page.waitForURL(/\/game\/[A-Z0-9]{4}/);
  await expect(host.page.getByTestId("lobby-code")).toBeVisible();
  return host.page.url().split("/").pop() ?? "";
}

/** Guest opens the invite link, picks a name and takes a seat. */
export async function joinTable(player: Player, code: string): Promise<void> {
  await player.page.goto(`/join/${formatCode(code)}`);
  await expect(player.page.getByRole("heading", { name: "Pull up a chair." })).toBeVisible();
  await player.page.getByLabel("What should we call you?").fill(player.name);
  await player.page.getByRole("button", { name: "Take a seat" }).click();
  await player.page.waitForURL(/\/game\/[A-Z0-9]{4}/);
}

export async function promptTitle(page: Page): Promise<string> {
  try {
    const title = await page.getByTestId("prompt-title").textContent({ timeout: 400 });
    return title?.trim() ?? "";
  } catch {
    return "";
  }
}

export async function waitForPrompt(page: Page, pattern: RegExp, timeout = 15_000): Promise<void> {
  await expect(page.getByTestId("prompt-title")).toHaveText(pattern, { timeout });
}

export async function currentTitles(players: Player[]): Promise<string[]> {
  return Promise.all(players.map(async (p) => `${p.name}: ${await promptTitle(p.page)}`));
}

/** Use the accessible target list to make a placement without pixel-hunting the canvas. */
export async function placeFromList(page: Page): Promise<void> {
  await page.getByTestId("toggle-target-list").click();
  const picker = page.getByTestId("target-picker");
  await expect(picker).toBeVisible();
  await picker.getByTestId("target-option").first().click();
  await expect(picker).toBeHidden();
}

/**
 * Drive the snake setup to completion. Each player places when their own
 * prompt invites them, mirroring how three humans would take turns.
 */
export async function driveSetup(
  players: Player[],
  trackers?: Map<Page, RoomTracker>,
): Promise<number> {
  const total = players.length * 4;
  let placed = 0;
  let canvasClicked = false;
  const deadline = Date.now() + 45_000;
  while (placed < total) {
    if (Date.now() > deadline) {
      throw new Error(
        `Setup stalled after ${placed}/${total} placements: ${(await currentTitles(players)).join(" | ")}`,
      );
    }
    let acted = false;
    for (const player of players) {
      const title = await promptTitle(player.page);
      if (/^Place (your|a road)/.test(title)) {
        // The very first settlement is placed by clicking the actual 3D canvas
        // (via a projected hit target), proving WebGL picking and the drag guard
        // work. Every later placement uses the accessible list for speed.
        let clickedOnCanvas = false;
        if (!canvasClicked && trackers) {
          const tracker = trackers.get(player.page);
          const view = tracker?.current()?.game;
          if (
            view &&
            view.phase === "setup_settlement" &&
            view.legal.settlementVertices.length > 0
          ) {
            await expect(player.page.locator("canvas")).toBeVisible({ timeout: 15_000 });
            await player.page.waitForTimeout(600);
            for (const id of view.legal.settlementVertices) {
              const point = projectTarget(view, "vertex", id);
              // Keep clear of the top HUD, bottom hand, and right player rail.
              if (!point || point.x < 360 || point.x > 1080 || point.y < 150 || point.y > 800)
                continue;
              await player.page.mouse.click(point.x, point.y);
              clickedOnCanvas = true;
              break;
            }
          }
          canvasClicked = true;
        }
        if (!clickedOnCanvas) {
          await placeFromList(player.page);
        }
        placed += 1;
        await expect
          .poll(async () => promptTitle(player.page), {
            timeout: 8_000,
            message: `${player.name} should finish ${title}`,
          })
          .not.toBe(title);
        acted = true;
        break;
      }
    }
    if (!acted) {
      await players[0].page.waitForTimeout(80);
    }
  }
  return placed;
}

/** Find whichever player is being asked to roll. */
export async function waitForRoller(players: Player[]): Promise<Player> {
  const deadline = Date.now() + 15_000;
  while (Date.now() < deadline) {
    for (const player of players) {
      const title = await promptTitle(player.page);
      if (/^Your turn — roll the dice/.test(title)) return player;
    }
    await players[0].page.waitForTimeout(80);
  }
  throw new Error(`No player has the roll prompt: ${(await currentTitles(players)).join(" | ")}`);
}

/**
 * Roll for the active player and resolve a seven (robber + steal) if needed.
 * Assumes the roller's hand does not require a discard (true for opening turns).
 */
export async function rollAndResolve(players: Player[]): Promise<Player> {
  const roller = await waitForRoller(players);
  await roller.page.getByTestId("roll-button").click();
  await expect
    .poll(async () => promptTitle(roller.page), {
      timeout: 15_000,
      message: `${roller.name} should finish rolling`,
    })
    .toMatch(/^(Trade and build|Move the robber)/);

  const dialog = roller.page.getByRole("dialog");

  // A seven needs a robber move, and possibly a steal choice. Poll for each
  // sub-step so slower software-rendered browsers never race the modal.
  await expect
    .poll(
      async () => {
        if (await dialog.isVisible().catch(() => false)) {
          const steal = dialog.getByRole("button", { name: /Steal/ });
          if (await steal.count()) {
            await steal.first().click();
            await expect
              .poll(async () => !(await dialog.isVisible().catch(() => false)), { timeout: 8_000 })
              .toBe(true);
            return "stealing";
          }
        }
        const title = await promptTitle(roller.page);
        if (/^Move the robber/.test(title)) {
          await placeFromList(roller.page);
          await expect
            .poll(async () => (await promptTitle(roller.page)) !== title, { timeout: 8_000 })
            .toBe(true);
          return "robbing";
        }
        return title;
      },
      { timeout: 20_000, message: `${roller.name} should reach the trade-and-build step` },
    )
    .toMatch(/^Trade and build/);
  await waitForPrompt(roller.page, /^Trade and build/);
  return roller;
}

export async function expectNoHorizontalOverflow(page: Page): Promise<void> {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - window.innerWidth,
  );
  expect(overflow, "page should not scroll horizontally").toBeLessThanOrEqual(1);
}
