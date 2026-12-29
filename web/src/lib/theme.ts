import type { HarborType, Terrain } from "@/protocol/board.gen";
import type { PlayerColor, Resource } from "@/protocol/game.gen";

export const RESOURCES: Resource[] = ["brick", "lumber", "wool", "grain", "ore"];

export interface ResourceMeta {
  id: Resource;
  label: string;
  plural: string;
  color: string;
  dark: string;
  light: string;
  soft: string;
  glyph: string;
}

export const RESOURCE_META: Record<Resource, ResourceMeta> = {
  brick: {
    id: "brick",
    label: "Brick",
    plural: "Bricks",
    color: "#c96543",
    dark: "#8f3f28",
    light: "#f3b08f",
    soft: "#f7d9c8",
    glyph: "▦",
  },
  lumber: {
    id: "lumber",
    label: "Lumber",
    plural: "Lumber",
    color: "#3f7d55",
    dark: "#255238",
    light: "#9bcba4",
    soft: "#d6ead7",
    glyph: "♠",
  },
  wool: {
    id: "wool",
    label: "Wool",
    plural: "Wool",
    color: "#7aa892",
    dark: "#426e5e",
    light: "#d4ebe1",
    soft: "#e3f0e8",
    glyph: "☁",
  },
  grain: {
    id: "grain",
    label: "Grain",
    plural: "Grain",
    color: "#dfa634",
    dark: "#9d6c17",
    light: "#f6d88f",
    soft: "#f8e7bd",
    glyph: "✾",
  },
  ore: {
    id: "ore",
    label: "Ore",
    plural: "Ore",
    color: "#6f8198",
    dark: "#3f4f63",
    light: "#c4d0df",
    soft: "#dde3ea",
    glyph: "◆",
  },
};

export interface PlayerColorMeta {
  id: PlayerColor;
  label: string;
  hex: string;
  light: string;
  dark: string;
  ink: string;
  emblem: "flame" | "wave" | "wheat" | "star";
}

export const PLAYER_COLORS: PlayerColor[] = ["crimson", "cobalt", "amber", "ivory"];

export const PLAYER_COLOR_META: Record<PlayerColor, PlayerColorMeta> = {
  crimson: {
    id: "crimson",
    label: "Crimson",
    hex: "#d5534a",
    light: "#f28f82",
    dark: "#8f2f2a",
    ink: "#3a1210",
    emblem: "flame",
  },
  cobalt: {
    id: "cobalt",
    label: "Cobalt",
    hex: "#3b78d6",
    light: "#83b3f5",
    dark: "#214c92",
    ink: "#0d1f3d",
    emblem: "wave",
  },
  amber: {
    id: "amber",
    label: "Amber",
    hex: "#eda63a",
    light: "#ffd47f",
    dark: "#a56b14",
    ink: "#3d2707",
    emblem: "wheat",
  },
  ivory: {
    id: "ivory",
    label: "Ivory",
    hex: "#f1e2c4",
    light: "#fffaf0",
    dark: "#b49c75",
    ink: "#3d3425",
    emblem: "star",
  },
};

export interface TerrainMeta {
  id: Terrain;
  label: string;
  resource?: Resource;
  top: string;
  side: string;
  edge: string;
  props: string;
  glow: string;
}

export const TERRAIN_META: Record<Terrain, TerrainMeta> = {
  forest: {
    id: "forest",
    label: "Forest",
    resource: "lumber",
    top: "#3f7c58",
    side: "#845b3c",
    edge: "#2c5b40",
    props: "#1f4d37",
    glow: "#a8dfb8",
  },
  pasture: {
    id: "pasture",
    label: "Pasture",
    resource: "wool",
    top: "#8dbb63",
    side: "#8b6944",
    edge: "#6b9a49",
    props: "#e9f1df",
    glow: "#d8f0a8",
  },
  fields: {
    id: "fields",
    label: "Fields",
    resource: "grain",
    top: "#e2b54b",
    side: "#9a7444",
    edge: "#bd8f31",
    props: "#f4d67a",
    glow: "#ffe39a",
  },
  hills: {
    id: "hills",
    label: "Hills",
    resource: "brick",
    top: "#c87957",
    side: "#8e563f",
    edge: "#a4583c",
    props: "#e7a37d",
    glow: "#ffc2a3",
  },
  mountains: {
    id: "mountains",
    label: "Mountains",
    resource: "ore",
    top: "#8b99a8",
    side: "#6b7682",
    edge: "#65717e",
    props: "#eef3f7",
    glow: "#d7e4f3",
  },
  desert: {
    id: "desert",
    label: "Desert",
    top: "#dfbf85",
    side: "#a88759",
    edge: "#bf9a62",
    props: "#caa66b",
    glow: "#ffe6b5",
  },
};

export const PLAYER_COLOR_HEX: Record<string, string> = {
  crimson: PLAYER_COLOR_META.crimson.hex,
  cobalt: PLAYER_COLOR_META.cobalt.hex,
  amber: PLAYER_COLOR_META.amber.hex,
  ivory: PLAYER_COLOR_META.ivory.hex,
};

/** Resource carried by a harbor, or null for a generic 3:1 harbor. */
export function harborResource(harbor?: HarborType | null): Resource | null {
  if (!harbor?.startsWith("2:1-")) return null;
  const res = harbor.slice(4);
  return res === "brick" || res === "lumber" || res === "wool" || res === "grain" || res === "ore"
    ? res
    : null;
}

export function harborLabel(harbor?: HarborType | null): string {
  if (!harbor) return "";
  const res = harborResource(harbor);
  return res ? `2:1 ${RESOURCE_META[res].label}` : "3:1 any";
}
