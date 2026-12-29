import type { Command } from "@/protocol/game.gen";
import type { LobbyCommand, RoomView, ServerMessage } from "@/protocol/room.gen";

export type ConnectionStatus = "idle" | "connecting" | "connected" | "reconnecting" | "closed";

export interface ToastNotice {
  id: number;
  kind: "error" | "info" | "success";
  message: string;
}

export interface RoomSnapshot {
  room: RoomView | null;
  events: ServerMessage["events"];
  eventSeq: number;
  connection: ConnectionStatus;
  toast: ToastNotice | null;
  rematchCode: string | null;
  removed: string | null;
}

export const EMPTY_ROOM_SNAPSHOT: RoomSnapshot = {
  room: null,
  events: undefined,
  eventSeq: 0,
  connection: "idle",
  toast: null,
  rematchCode: null,
  removed: null,
};

function socketUrl(code: string): string {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  return `${protocol}//${window.location.host}/api/ws/games/${encodeURIComponent(code)}`;
}

function capitalize(message: string): string {
  if (!message) return message;
  return message.charAt(0).toUpperCase() + message.slice(1);
}

/**
 * RoomSocket owns one browser's WebSocket: sequence-numbered commands,
 * automatic reconnect with backoff, fresh snapshots on reconnect, and a tiny
 * external store that React reads through useSyncExternalStore.
 */
export class RoomSocket {
  private readonly code: string;
  private ws: WebSocket | null = null;
  private stopped = false;
  private disposed = false;
  private retry = 0;
  private reconnectTimer: number | null = null;
  private seq = 0;
  private listeners = new Set<() => void>();
  private snapshot: RoomSnapshot = { ...EMPTY_ROOM_SNAPSHOT, connection: "connecting" };
  private noticeID = 0;

  constructor(code: string) {
    this.code = code;
    this.connect();
  }

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  };

  getSnapshot = (): RoomSnapshot => this.snapshot;

  private emit(patch: Partial<RoomSnapshot>) {
    this.snapshot = { ...this.snapshot, ...patch };
    for (const listener of this.listeners) listener();
  }

  private notice(kind: ToastNotice["kind"], message: string) {
    this.noticeID += 1;
    this.emit({ toast: { id: this.noticeID, kind, message: capitalize(message) } });
  }

  private connect() {
    if (this.stopped || this.disposed) return;
    this.emit({
      connection: this.retry === 0 ? "connecting" : "reconnecting",
    });
    let ws: WebSocket;
    try {
      ws = new WebSocket(socketUrl(this.code));
    } catch {
      this.scheduleReconnect();
      return;
    }
    this.ws = ws;

    ws.onopen = () => {
      if (this.ws !== ws) return;
      this.retry = 0;
      this.emit({ connection: "connected" });
    };

    ws.onmessage = (event) => {
      if (this.ws !== ws) return;
      if (typeof event.data !== "string") return;
      let message: ServerMessage;
      try {
        message = JSON.parse(event.data) as ServerMessage;
      } catch {
        return;
      }
      this.handleMessage(message);
    };

    ws.onclose = (event) => {
      if (this.ws !== ws) return;
      this.ws = null;
      if (this.stopped || this.disposed || this.snapshot.removed) return;
      // 1008 (policy violation) means we are not seated / table expired: retrying cannot help.
      if (event.code === 1008) {
        const reason = event.reason || "You're not seated at this table anymore.";
        this.stopped = true;
        this.emit({ connection: "closed", removed: capitalize(reason) });
        return;
      }
      this.scheduleReconnect();
    };

    ws.onerror = () => {
      // onclose always follows; reconnect is handled there.
    };
  }

  private scheduleReconnect() {
    if (this.stopped || this.disposed) return;
    this.emit({ connection: "reconnecting" });
    const delay =
      Math.min(5000, 500 * 2 ** Math.min(this.retry, 4)) + Math.floor(Math.random() * 250);
    this.retry += 1;
    if (this.reconnectTimer !== null) window.clearTimeout(this.reconnectTimer);
    this.reconnectTimer = window.setTimeout(() => {
      this.reconnectTimer = null;
      this.connect();
    }, delay);
  }

  private handleMessage(message: ServerMessage) {
    switch (message.type) {
      case "room": {
        if (!message.room) return;
        const room = message.room;
        this.seq = Math.max(this.seq, room.yourLastSeq ?? 0);
        const events = message.events && message.events.length > 0 ? message.events : undefined;
        this.emit({
          room,
          connection: "connected",
          ...(events ? { events, eventSeq: this.snapshot.eventSeq + 1 } : {}),
        });
        break;
      }
      case "error": {
        if (message.room) {
          const room = message.room;
          this.seq = Math.max(this.seq, room.yourLastSeq ?? 0);
          this.noticeID += 1;
          this.emit({
            room,
            connection: "connected",
            toast: {
              id: this.noticeID,
              kind: "error",
              message: capitalize(message.message ?? "That didn't work."),
            },
          });
        } else {
          this.notice("error", message.message ?? "That didn't work.");
        }
        break;
      }
      case "rematch": {
        if (!message.code) return;
        this.emit({ rematchCode: message.code, connection: "connected" });
        this.notice("success", message.message ?? "The host started a rematch.");
        break;
      }
      case "removed": {
        this.stopped = true;
        this.emit({
          removed: message.message ?? "You were removed from this table.",
          connection: "closed",
        });
        break;
      }
      default:
        break;
    }
  }

  private send(envelope: Record<string, unknown>): boolean {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      this.notice("error", "Still reconnecting to the table. Try again in a moment.");
      return false;
    }
    this.seq += 1;
    try {
      this.ws.send(JSON.stringify({ ...envelope, seq: this.seq }));
      return true;
    } catch {
      this.notice("error", "The message couldn't be sent. Reconnecting…");
      return false;
    }
  }

  sendCommand(command: Command): boolean {
    return this.send({ type: "command", command });
  }

  sendLobby(lobby: LobbyCommand): boolean {
    return this.send({ type: "lobby", lobby });
  }

  reconnectNow() {
    if (this.disposed || this.stopped) return;
    if (this.reconnectTimer !== null) {
      window.clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.ws) {
      const old = this.ws;
      this.ws = null;
      old.close();
    }
    this.connect();
  }

  dispose() {
    this.disposed = true;
    this.stopped = true;
    if (this.reconnectTimer !== null) {
      window.clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.ws) {
      const old = this.ws;
      this.ws = null;
      old.close(1000, "leaving");
    }
    this.listeners.clear();
  }
}

export function connectionLabel(connection: ConnectionStatus): string {
  switch (connection) {
    case "connected":
      return "Live";
    case "connecting":
      return "Connecting…";
    case "reconnecting":
      return "Reconnecting…";
    case "closed":
      return "Offline";
    default:
      return "Idle";
  }
}
