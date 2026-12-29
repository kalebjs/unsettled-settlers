import type { ThreeEvent } from "@react-three/fiber";

/** Raycast opt-out for decorative geometry; only hit proxies should be pickable. */
export const NO_RAYCAST = () => null;

/** True when a tap/click was actually an orbit drag. */
export function isClick(event: ThreeEvent<MouseEvent>): boolean {
  return event.delta <= 7;
}

/** Deterministic pseudo-random value in [0, 1) from small integer salts. */
export function hash01(a: number, b = 0, c = 0): number {
  let h = 2166136261 ^ ((a + 1) * 374761393);
  h = Math.imul(h ^ (h >>> 15), 2246822519);
  h ^= Math.imul(b + 17, 3266489917);
  h = Math.imul(h ^ (h >>> 13), 668265263);
  h ^= Math.imul(c + 31, 374761393);
  h ^= h >>> 16;
  return (h >>> 0) / 4294967296;
}

export function hashRange(a: number, b: number, c: number, min: number, max: number): number {
  return min + hash01(a, b, c) * (max - min);
}
