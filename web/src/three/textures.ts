import * as THREE from "three";
import { harborResource, RESOURCE_META, RESOURCES } from "@/lib/theme";
import type { HarborType } from "@/protocol/board.gen";
import type { Resource } from "@/protocol/game.gen";

/** Y coordinate of a terrain tile's top surface. Shared by tiles, props and pieces. */
export const TOP_Y = 0.33;

const textureCache = new Map<string, THREE.CanvasTexture>();

function makeCanvas(width: number, height: number): [HTMLCanvasElement, CanvasRenderingContext2D] {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("2D canvas is not available");
  return [canvas, ctx];
}

function finish(canvas: HTMLCanvasElement, anisotropy = 8): THREE.CanvasTexture {
  const tex = new THREE.CanvasTexture(canvas);
  tex.colorSpace = THREE.SRGBColorSpace;
  tex.anisotropy = anisotropy;
  tex.needsUpdate = true;
  return tex;
}

/** Number token face with SN Pro numerals and classic probability pips. */
export function numberTokenTexture(n: number): THREE.CanvasTexture {
  const key = `number-${n}`;
  const cached = textureCache.get(key);
  if (cached) return cached;
  const [canvas, ctx] = makeCanvas(256, 256);
  const red = n === 6 || n === 8;
  const ink = red ? "#a52f28" : "#2b241c";
  ctx.clearRect(0, 0, 256, 256);
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillStyle = ink;
  // SN Pro 800/900 is loaded before the app renders (see main.tsx).
  ctx.font = '900 118px "SN Pro Variable", "SN Pro", sans-serif';
  ctx.fillText(String(n), 128, 106);

  const ways =
    n === 2 || n === 12
      ? 1
      : n === 3 || n === 11
        ? 2
        : n === 4 || n === 10
          ? 3
          : n === 5 || n === 9
            ? 4
            : 5;
  const gap = 19;
  const startX = 128 - ((ways - 1) * gap) / 2;
  ctx.fillStyle = red ? "#c0473d" : "#6b5337";
  for (let i = 0; i < ways; i++) {
    ctx.beginPath();
    ctx.arc(startX + i * gap, 196, 6.4, 0, Math.PI * 2);
    ctx.fill();
  }
  // A tiny decorative divider under the number.
  ctx.strokeStyle = red ? "rgba(165,47,40,.35)" : "rgba(107,83,55,.32)";
  ctx.lineWidth = 3;
  ctx.lineCap = "round";
  ctx.beginPath();
  ctx.moveTo(98, 164);
  ctx.lineTo(158, 164);
  ctx.stroke();

  const tex = finish(canvas);
  textureCache.set(key, tex);
  return tex;
}

function drawResourceGlyph(
  ctx: CanvasRenderingContext2D,
  resource: Resource,
  x: number,
  y: number,
  size: number,
  color: string,
) {
  ctx.save();
  ctx.translate(x, y);
  const s = size / 32;
  ctx.scale(s, s);
  ctx.fillStyle = color;
  ctx.strokeStyle = color;
  switch (resource) {
    case "brick": {
      const brick = (bx: number, by: number, w: number, h: number) => {
        ctx.beginPath();
        ctx.roundRect(bx, by, w, h, 2.2);
        ctx.fill();
      };
      brick(-13, 2, 11, 7);
      brick(2, 2, 11, 7);
      brick(-5.5, -6, 11, 7);
      break;
    }
    case "lumber": {
      ctx.fillRect(-1.5, 7, 3, 8);
      ctx.beginPath();
      ctx.moveTo(0, -15);
      ctx.lineTo(10, 0);
      ctx.lineTo(3.4, 0);
      ctx.lineTo(12, 9);
      ctx.lineTo(-12, 9);
      ctx.lineTo(-3.4, 0);
      ctx.lineTo(-10, 0);
      ctx.closePath();
      ctx.fill();
      break;
    }
    case "wool": {
      const circles: [number, number, number][] = [
        [-7, 1, 6],
        [0, -4, 5.5],
        [6, 0, 6],
        [1, 5, 5],
        [10, -3, 4],
      ];
      for (const [cx, cy, r] of circles) {
        ctx.beginPath();
        ctx.arc(cx, cy, r, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.lineWidth = 3;
      ctx.lineCap = "round";
      ctx.beginPath();
      ctx.moveTo(11, -4);
      ctx.lineTo(15, -1);
      ctx.stroke();
      break;
    }
    case "grain": {
      ctx.lineWidth = 2.4;
      ctx.lineCap = "round";
      ctx.beginPath();
      ctx.moveTo(0, 15);
      ctx.lineTo(0, -10);
      ctx.stroke();
      const grains: [number, number, number][] = [
        [-4.5, -8, -38],
        [4.5, -8, 38],
        [-4.5, -1, -38],
        [4.5, -1, 38],
        [0, -13, 0],
        [0, -4, 0],
      ];
      for (const [gx, gy, deg] of grains) {
        ctx.save();
        ctx.translate(gx, gy);
        ctx.rotate((deg * Math.PI) / 180);
        ctx.beginPath();
        ctx.ellipse(0, 0, 2.8, 4.6, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.restore();
      }
      break;
    }
    case "ore": {
      ctx.beginPath();
      ctx.moveTo(0, -15);
      ctx.lineTo(12, -5);
      ctx.lineTo(8, 13);
      ctx.lineTo(-8, 13);
      ctx.lineTo(-12, -5);
      ctx.closePath();
      ctx.fill();
      ctx.strokeStyle = "rgba(255,255,255,.38)";
      ctx.lineWidth = 1.5;
      ctx.beginPath();
      ctx.moveTo(0, -15);
      ctx.lineTo(-3, -5);
      ctx.lineTo(0, 13);
      ctx.moveTo(3, -5);
      ctx.lineTo(12, -5);
      ctx.moveTo(-3, -5);
      ctx.lineTo(-12, -5);
      ctx.stroke();
      break;
    }
  }
  ctx.restore();
}

/** Harbor sign sprite: a carved wooden board showing rate and resource. */
export function harborTexture(harbor: HarborType): THREE.CanvasTexture {
  const key = `harbor-${harbor}`;
  const cached = textureCache.get(key);
  if (cached) return cached;
  const [canvas, ctx] = makeCanvas(512, 256);
  ctx.clearRect(0, 0, 512, 256);

  // Hanging plank.
  ctx.save();
  ctx.shadowColor = "rgba(0,0,0,.45)";
  ctx.shadowBlur = 18;
  ctx.shadowOffsetY = 8;
  ctx.beginPath();
  ctx.roundRect(18, 36, 476, 184, 38);
  ctx.fillStyle = "#8d5c37";
  ctx.fill();
  ctx.restore();

  const grad = ctx.createLinearGradient(0, 36, 0, 220);
  grad.addColorStop(0, "rgba(255,224,170,.32)");
  grad.addColorStop(0.45, "rgba(255,224,170,.05)");
  grad.addColorStop(1, "rgba(53,28,12,.25)");
  ctx.fillStyle = grad;
  ctx.beginPath();
  ctx.roundRect(18, 36, 476, 184, 38);
  ctx.fill();
  ctx.lineWidth = 10;
  ctx.strokeStyle = "#5c381f";
  ctx.stroke();
  ctx.lineWidth = 3;
  ctx.strokeStyle = "rgba(255,225,182,.25)";
  ctx.beginPath();
  ctx.roundRect(31, 49, 450, 158, 28);
  ctx.stroke();
  // Wood grain hints.
  ctx.strokeStyle = "rgba(60,33,15,.18)";
  ctx.lineWidth = 2.5;
  for (let i = 0; i < 4; i++) {
    ctx.beginPath();
    ctx.moveTo(52, 70 + i * 34);
    ctx.bezierCurveTo(180, 62 + i * 34, 300, 78 + i * 34, 462, 68 + i * 34);
    ctx.stroke();
  }

  const resource = harborResource(harbor);
  const rateText = resource ? "2:1" : "3:1";
  ctx.fillStyle = "#fff3d9";
  ctx.textAlign = "left";
  ctx.textBaseline = "middle";
  ctx.font = '900 104px "SN Pro Variable", "SN Pro", sans-serif';
  ctx.fillText(rateText, 54, 123);
  ctx.font = '800 29px "SN Pro Variable", "SN Pro", sans-serif';
  ctx.fillStyle = "#f2b441";
  ctx.fillText(resource ? RESOURCE_META[resource].label.toUpperCase() : "ANY RESOURCE", 60, 188);

  // Resource medallion on the right.
  const circleX = 402;
  const circleY = 126;
  ctx.beginPath();
  ctx.arc(circleX, circleY, 52, 0, Math.PI * 2);
  ctx.fillStyle = resource ? RESOURCE_META[resource].color : "#2b6f6c";
  ctx.fill();
  ctx.lineWidth = 7;
  ctx.strokeStyle = "rgba(255,244,220,.85)";
  ctx.stroke();
  if (resource) {
    drawResourceGlyph(ctx, resource, circleX, circleY, 62, "#fff8e8");
  } else {
    // A little compass/ship-wheel mark for generic harbors.
    ctx.strokeStyle = "#fff8e8";
    ctx.fillStyle = "#fff8e8";
    ctx.lineWidth = 7;
    ctx.lineCap = "round";
    for (let i = 0; i < 4; i++) {
      const a = (i * Math.PI) / 2;
      ctx.beginPath();
      ctx.moveTo(circleX + Math.cos(a) * 10, circleY + Math.sin(a) * 10);
      ctx.lineTo(circleX + Math.cos(a) * 32, circleY + Math.sin(a) * 32);
      ctx.stroke();
    }
    ctx.beginPath();
    ctx.arc(circleX, circleY, 9, 0, Math.PI * 2);
    ctx.fill();
  }
  // Rope holes.
  ctx.fillStyle = "#4c2e19";
  for (const x of [52, 460]) {
    ctx.beginPath();
    ctx.arc(x, 62, 8, 0, Math.PI * 2);
    ctx.fill();
  }

  const tex = finish(canvas);
  textureCache.set(key, tex);
  return tex;
}

export function preloadHarborTextures() {
  const harbors: HarborType[] = ["3:1", ...RESOURCES.map((r) => `2:1-${r}` as HarborType)];
  for (const h of harbors) harborTexture(h);
}
