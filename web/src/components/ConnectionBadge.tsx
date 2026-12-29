import { LoaderCircle, Wifi, WifiOff } from "lucide-react";
import { cn } from "@/lib/cn";
import type { ConnectionStatus } from "@/state/roomSocket";

export function ConnectionBadge({
  status,
  compact = false,
}: {
  status: ConnectionStatus;
  compact?: boolean;
}) {
  const live = status === "connected";
  const busy = status === "connecting" || status === "reconnecting" || status === "idle";
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[0.65rem] font-extrabold uppercase tracking-[0.1em]",
        live && "border-foam/30 bg-foam/10 text-foam",
        busy && "border-gold/30 bg-gold/10 text-gold",
        !live && !busy && "border-coral/40 bg-coral/15 text-coral",
      )}
      role="status"
      aria-live="polite"
    >
      {live ? (
        <Wifi className="h-3.5 w-3.5" />
      ) : busy ? (
        <LoaderCircle className="h-3.5 w-3.5 animate-spin" />
      ) : (
        <WifiOff className="h-3.5 w-3.5" />
      )}
      {!compact &&
        (live
          ? "Live"
          : status === "reconnecting"
            ? "Reconnecting"
            : status === "connecting"
              ? "Connecting"
              : status === "idle"
                ? "Starting"
                : "Offline")}
    </span>
  );
}
