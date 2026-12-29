import { z } from "zod";
import type { Board } from "@/protocol/board.gen";
import type { InvitePreview } from "@/protocol/room.gen";
import { normalizeCode } from "./game";

export interface Session {
  id: string;
  displayName: string;
}

export interface GameCreated {
  code: string;
  displayCode: string;
  path: string;
}

export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, {
      method,
      credentials: "same-origin",
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError("Can't reach the game server. Check your connection and try again.", 0);
  }
  const text = await response.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }
  if (!response.ok) {
    const message =
      typeof data === "object" && data !== null && "error" in data && typeof data.error === "string"
        ? data.error
        : `The server answered with an error (${response.status}).`;
    throw new ApiError(message, response.status);
  }
  return data as T;
}

export const api = {
  async getSession(): Promise<Session | null> {
    const data = await request<{ session: Session | null }>("GET", "/api/session");
    return data.session;
  },

  async setSession(displayName: string): Promise<Session> {
    const data = await request<{ session: Session }>("POST", "/api/session", { displayName });
    return data.session;
  },

  createGame(): Promise<GameCreated> {
    return request<GameCreated>("POST", "/api/games");
  },

  previewGame(code: string): Promise<InvitePreview> {
    return request<InvitePreview>("GET", `/api/games/${encodeURIComponent(normalizeCode(code))}`);
  },

  joinGame(code: string): Promise<GameCreated> {
    return request<GameCreated>(
      "POST",
      `/api/games/${encodeURIComponent(normalizeCode(code))}/join`,
    );
  },

  sampleBoard(): Promise<Board> {
    return request<Board>("GET", "/api/board/sample");
  },
};

const nameSchema = z
  .string()
  .trim()
  .min(1, "Enter a name so friends know who you are.")
  .max(24, "Names can be at most 24 characters.")
  .refine(
    (value) => [...value].every((char) => char.charCodeAt(0) >= 32 && char.charCodeAt(0) !== 127),
    {
      message: "Names can't contain control characters.",
    },
  );

export function validateDisplayName(
  raw: string,
): { ok: true; value: string } | { ok: false; error: string } {
  const result = nameSchema.safeParse(raw);
  if (result.success) return { ok: true, value: result.data };
  return { ok: false, error: result.error.issues[0]?.message ?? "Choose a valid name." };
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof Error) return error.message;
  return "Something went wrong. Please try again.";
}
