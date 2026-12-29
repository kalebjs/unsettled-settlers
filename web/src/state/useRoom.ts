import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { EMPTY_ROOM_SNAPSHOT, type RoomSnapshot, RoomSocket } from "./roomSocket";

const noopSubscribe = () => () => {};
const emptySnapshot = () => EMPTY_ROOM_SNAPSHOT;

/**
 * Creates a RoomSocket for a normalized invite code and disposes it when the
 * code changes or the page unmounts. Pass undefined to stay disconnected.
 */
export function useRoomSocket(code: string | undefined): {
  socket: RoomSocket | null;
  snapshot: RoomSnapshot;
  resetSignal: number;
  recenter: () => void;
} {
  const [socket, setSocket] = useState<RoomSocket | null>(null);
  const [resetSignal, setResetSignal] = useState(0);

  useEffect(() => {
    if (!code) {
      setSocket(null);
      return;
    }
    const next = new RoomSocket(code);
    setSocket(next);
    return () => {
      next.dispose();
      setSocket((current) => (current === next ? null : current));
    };
  }, [code]);

  const snapshot = useSyncExternalStore(
    socket ? socket.subscribe : noopSubscribe,
    socket ? socket.getSnapshot : emptySnapshot,
    socket ? socket.getSnapshot : emptySnapshot,
  );

  return {
    socket,
    snapshot,
    resetSignal,
    recenter: () => setResetSignal((value) => value + 1),
  };
}

/** Keeps a ref to the latest value for stable callbacks. */
export function useLatest<T>(value: T) {
  const ref = useRef(value);
  useEffect(() => {
    ref.current = value;
  }, [value]);
  return ref;
}
