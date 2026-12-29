import { Canvas } from "@react-three/fiber";
import { useMemo } from "react";
import * as THREE from "three";
import type { ActiveTargets, TargetKind } from "@/lib/game";
import type { Board } from "@/protocol/board.gen";
import type { Event as GameEvent, View } from "@/protocol/game.gen";
import { BoardScene } from "./BoardScene";

interface BoardCanvasProps {
  board: Board;
  showcase?: boolean;
  view?: View;
  events?: GameEvent[];
  eventSeq?: number;
  targets?: ActiveTargets | null;
  onTarget?: (kind: TargetKind, id: number) => void;
  resetSignal?: number;
  className?: string;
}

/**
 * WebGL host for the diorama. The Canvas is transparent so CSS gradients show
 * around the table; DPR is capped (lower on touch devices) to keep phones cool.
 */
export function BoardCanvas({
  board,
  showcase = false,
  view,
  events,
  eventSeq = 0,
  targets,
  onTarget,
  resetSignal = 0,
  className,
}: BoardCanvasProps) {
  const coarse = useMemo(
    () => typeof window !== "undefined" && window.matchMedia("(pointer: coarse)").matches,
    [],
  );
  const initialPortrait =
    typeof window !== "undefined" && window.innerWidth / window.innerHeight < 0.86;
  const initialPosition: [number, number, number] = showcase
    ? [0, 12.6, 14.3]
    : initialPortrait
      ? [0, 21.5, 19.5]
      : [0, 12.7, 14.25];

  return (
    <Canvas
      className={className}
      shadows
      dpr={[1, coarse ? 1.6 : 2]}
      camera={{
        fov: showcase ? 34 : initialPortrait ? 38 : 34,
        position: initialPosition,
        near: 0.1,
        far: 90,
      }}
      gl={{ antialias: true, alpha: true, powerPreference: "high-performance" }}
      onCreated={({ gl }) => {
        gl.toneMapping = THREE.ACESFilmicToneMapping;
        gl.toneMappingExposure = 1.06;
        gl.shadowMap.enabled = true;
      }}
    >
      <BoardScene
        board={board}
        showcase={showcase}
        view={view}
        events={events}
        eventSeq={eventSeq}
        targets={targets}
        onTarget={onTarget}
        resetSignal={resetSignal}
      />
    </Canvas>
  );
}
