import { type ComponentProps, lazy, Suspense } from "react";
import type { BoardCanvas as BoardCanvasComponent } from "./GameCanvas";

// Three.js, React Three Fiber and Drei make up the largest part of the bundle.
// Loading the canvas on demand lets the 2D shell paint immediately and keeps
// the initial JavaScript payload small for phones.
const LoadedCanvas = lazy(() =>
  import("./GameCanvas").then((module) => ({ default: module.BoardCanvas })),
);

type Props = ComponentProps<typeof BoardCanvasComponent>;

export function BoardCanvas(props: Props) {
  return (
    <Suspense
      fallback={
        <div className="grid h-full w-full place-items-center" role="status" aria-live="polite">
          <span className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.06] px-4 py-2 text-xs font-bold uppercase tracking-[0.14em] text-parchment/60">
            <span className="h-2 w-2 animate-pulse rounded-full bg-gold" />
            Setting the table
          </span>
        </div>
      }
    >
      <LoadedCanvas {...props} />
    </Suspense>
  );
}
