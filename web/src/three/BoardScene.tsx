import { OrbitControls, RoundedBox } from "@react-three/drei";
import { type ThreeEvent, useFrame, useThree } from "@react-three/fiber";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import * as THREE from "three";
import type { ActiveTargets, TargetKind } from "@/lib/game";
import { PLAYER_COLOR_META, type PlayerColorMeta } from "@/lib/theme";
import type { Board } from "@/protocol/board.gen";
import type { Event as GameEvent, View } from "@/protocol/game.gen";
import { DiceSet } from "./Dice";
import { Harbors } from "./Harbors";
import { HexTile } from "./HexTile";
import { CityPiece, RoadPiece, RobberPiece, SettlementPiece } from "./Pieces";
import { TOP_Y } from "./textures";
import { isClick, NO_RAYCAST } from "./util";

export interface BoardSceneProps {
  board: Board;
  showcase?: boolean;
  view?: View;
  events?: GameEvent[];
  eventSeq?: number;
  targets?: ActiveTargets | null;
  onTarget?: (kind: TargetKind, id: number) => void;
  resetSignal?: number;
}

const TABLE_TOP = -0.36;
const SEA_TOP = -0.24;

/** Slowly breathing foam rings around the island. */
function SeaRings() {
  const rings = useRef<(THREE.Mesh | null)[]>([]);
  const radii = [4.76, 5.08, 5.42, 5.76];
  useFrame(({ clock }) => {
    rings.current.forEach((ring, i) => {
      if (!ring) return;
      const t = clock.elapsedTime * 0.55 + i * 1.3;
      const s = 1 + Math.sin(t) * 0.012;
      ring.scale.setScalar(s);
      const mat = ring.material as THREE.MeshBasicMaterial;
      mat.opacity = 0.28 + Math.sin(t + 1) * 0.12;
    });
  });
  return (
    <group>
      {radii.map((r, i) => (
        <mesh
          key={r}
          ref={(el) => {
            rings.current[i] = el;
          }}
          position={[0, SEA_TOP + 0.006, 0]}
          rotation={[Math.PI / 2, 0, 0]}
          raycast={NO_RAYCAST}
        >
          <torusGeometry args={[r, 0.024 + i * 0.004, 6, 120]} />
          <meshBasicMaterial
            color="#d8f5ef"
            transparent
            opacity={0.34}
            depthWrite={false}
            toneMapped={false}
          />
        </mesh>
      ))}
    </group>
  );
}

function TableAndSea() {
  return (
    <group>
      {/* Big round wooden table */}
      <mesh position={[0, -0.74, 0]} receiveShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[8.9, 9.2, 0.72, 72]} />
        <meshStandardMaterial color="#5f3b22" roughness={0.82} />
      </mesh>
      {/* Lighter tabletop inlay with concentric plank rings */}
      <mesh position={[0, TABLE_TOP - 0.025, 0]} receiveShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[8.45, 8.6, 0.05, 72]} />
        <meshStandardMaterial color="#7b4f30" roughness={0.78} />
      </mesh>
      {[8.42, 8.0, 7.55, 7.05, 6.55].map((r, i) => (
        <mesh
          key={r}
          position={[0, TABLE_TOP + 0.002, 0]}
          rotation={[Math.PI / 2, 0, 0]}
          raycast={NO_RAYCAST}
        >
          <torusGeometry args={[r, i === 0 ? 0.055 : 0.018, 8, 96]} />
          <meshStandardMaterial
            color={i === 0 ? "#3e2414" : "#a26e46"}
            roughness={0.8}
            transparent={i !== 0}
            opacity={i === 0 ? 1 : 0.28}
          />
        </mesh>
      ))}
      {/* Deep teal sea disc */}
      <mesh position={[0, -0.32, 0]} receiveShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[5.92, 5.96, 0.16, 72]} />
        <meshStandardMaterial
          color="#155b63"
          roughness={0.26}
          metalness={0.18}
          emissive="#062b30"
          emissiveIntensity={0.35}
        />
      </mesh>
      {/* A darker trough right around the sand */}
      <mesh position={[0, SEA_TOP + 0.004, 0]} rotation={[-Math.PI / 2, 0, 0]} raycast={NO_RAYCAST}>
        <ringGeometry args={[4.64, 5.35, 96]} />
        <meshBasicMaterial color="#0a3238" transparent opacity={0.38} depthWrite={false} />
      </mesh>
      <SeaRings />
      {/* Sandy island base beneath the tiles */}
      <mesh position={[0, -0.12, 0]} receiveShadow castShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[4.6, 4.78, 0.24, 64]} />
        <meshStandardMaterial color="#d8b983" roughness={0.92} />
      </mesh>
      <mesh
        position={[0, -0.004, 0]}
        rotation={[-Math.PI / 2, 0, 0]}
        receiveShadow
        raycast={NO_RAYCAST}
      >
        <circleGeometry args={[4.56, 64]} />
        <meshStandardMaterial color="#e7cc9b" roughness={0.94} />
      </mesh>
      <mesh position={[0, SEA_TOP + 0.02, 0]} rotation={[Math.PI / 2, 0, 0]} raycast={NO_RAYCAST}>
        <torusGeometry args={[4.66, 0.045, 8, 96]} />
        <meshStandardMaterial color="#f5e5c6" roughness={0.85} transparent opacity={0.85} />
      </mesh>
    </group>
  );
}

interface PieceLayerProps {
  board: Board;
  view: View;
}

function PiecesLayer({ board, view }: PieceLayerProps) {
  const players = useMemo(() => new Map(view.players.map((p) => [p.id, p])), [view.players]);
  const robberHex = board.hexes[view.robberHex] ?? board.hexes[0];
  return (
    <group>
      {view.roads.map((ownerId, edgeId) => {
        if (!ownerId) return null;
        const player = players.get(ownerId);
        const edge = board.edges[edgeId];
        if (!player || !edge) return null;
        const a = board.vertices[edge.a];
        const b = board.vertices[edge.b];
        return (
          <RoadPiece
            key={`road-${edgeId}`}
            ax={a.x}
            az={a.z}
            bx={b.x}
            bz={b.z}
            color={player.color}
          />
        );
      })}
      {view.settlements.map((ownerId, vertexId) => {
        if (!ownerId || view.cities[vertexId]) return null;
        const player = players.get(ownerId);
        const vertex = board.vertices[vertexId];
        if (!player || !vertex) return null;
        return (
          <SettlementPiece
            key={`settlement-${vertexId}`}
            x={vertex.x}
            z={vertex.z}
            color={player.color}
          />
        );
      })}
      {view.cities.map((ownerId, vertexId) => {
        if (!ownerId) return null;
        const player = players.get(ownerId);
        const vertex = board.vertices[vertexId];
        if (!player || !vertex) return null;
        return (
          <CityPiece key={`city-${vertexId}`} x={vertex.x} z={vertex.z} color={player.color} />
        );
      })}
      {robberHex ? <RobberPiece hexX={robberHex.x} hexZ={robberHex.z} /> : null}
    </group>
  );
}

function PulseRing({
  position,
  inner,
  outer,
  color,
  phase = 0,
  strong = false,
}: {
  position: [number, number, number];
  inner: number;
  outer: number;
  color: string;
  phase?: number;
  strong?: boolean;
}) {
  const ref = useRef<THREE.Mesh>(null);
  const mat = useRef<THREE.MeshBasicMaterial>(null);
  useFrame(({ clock }) => {
    const t = clock.elapsedTime * 2.6 + phase;
    const s = 1 + Math.sin(t) * (strong ? 0.07 : 0.045);
    ref.current?.scale.setScalar(s);
    if (mat.current) mat.current.opacity = (strong ? 0.95 : 0.72) + Math.sin(t) * 0.16;
  });
  return (
    <mesh ref={ref} position={position} rotation={[-Math.PI / 2, 0, 0]} raycast={NO_RAYCAST}>
      <ringGeometry args={[inner, outer, 40]} />
      <meshBasicMaterial
        ref={mat}
        color={color}
        transparent
        opacity={0.85}
        depthWrite={false}
        side={THREE.DoubleSide}
        toneMapped={false}
      />
    </mesh>
  );
}

function GhostSettlement({
  x,
  z,
  meta,
  city,
}: {
  x: number;
  z: number;
  meta: PlayerColorMeta;
  city: boolean;
}) {
  const width = city ? 0.46 : 0.34;
  const height = city ? 0.56 : 0.3;
  return (
    <group position={[x, TOP_Y, z]}>
      <mesh position={[0, height / 2, 0]} raycast={NO_RAYCAST}>
        <boxGeometry args={[width, height, width]} />
        <meshStandardMaterial
          color={meta.hex}
          transparent
          opacity={0.62}
          depthWrite={false}
          roughness={0.5}
        />
      </mesh>
      <mesh
        position={[0, height + (city ? 0.2 : 0.1), 0]}
        rotation={[0, Math.PI / 4, 0]}
        raycast={NO_RAYCAST}
      >
        <coneGeometry args={[city ? 0.32 : 0.27, city ? 0.24 : 0.22, 4]} />
        <meshStandardMaterial
          color={meta.dark}
          transparent
          opacity={0.72}
          depthWrite={false}
          roughness={0.6}
          flatShading
        />
      </mesh>
    </group>
  );
}

function GhostRoad({
  ax,
  az,
  bx,
  bz,
  meta,
}: {
  ax: number;
  az: number;
  bx: number;
  bz: number;
  meta: PlayerColorMeta;
}) {
  const dx = bx - ax;
  const dz = bz - az;
  const length = Math.hypot(dx, dz);
  const angle = -Math.atan2(dz, dx);
  return (
    <RoundedBox
      args={[length - 0.18, 0.19, 0.27]}
      radius={0.07}
      smoothness={3}
      position={[(ax + bx) / 2, TOP_Y + 0.14, (az + bz) / 2]}
      rotation={[0, angle, 0]}
      raycast={NO_RAYCAST}
    >
      <meshStandardMaterial
        color={meta.hex}
        transparent
        opacity={0.6}
        depthWrite={false}
        emissive={meta.hex}
        emissiveIntensity={0.25}
      />
    </RoundedBox>
  );
}

function TargetMarkers({
  board,
  view,
  targets,
  onTarget,
}: {
  board: Board;
  view: View;
  targets: ActiveTargets;
  onTarget: (kind: TargetKind, id: number) => void;
}) {
  const [hovered, setHovered] = useState<number | null>(null);
  const player = view.players[view.yourIndex];
  const meta = PLAYER_COLOR_META[player?.color ?? "crimson"] ?? PLAYER_COLOR_META.crimson;

  useEffect(() => {
    setHovered(null);
  }, [targets.kind, targets.command]);

  useEffect(() => {
    return () => {
      document.body.style.cursor = "";
    };
  }, []);

  const setCursor = (hover: boolean) => {
    document.body.style.cursor = hover ? "pointer" : "";
  };

  const handleClick = (event: ThreeEvent<MouseEvent>, id: number) => {
    event.stopPropagation();
    if (!isClick(event)) return;
    onTarget(targets.kind, id);
  };

  if (targets.kind === "vertex") {
    return (
      <group>
        {targets.ids.map((id, i) => {
          const v = board.vertices[id];
          if (!v) return null;
          const isHovered = hovered === id;
          return (
            <group key={`target-v-${id}`}>
              <PulseRing
                position={[v.x, TOP_Y + 0.052, v.z]}
                inner={0.25}
                outer={0.34}
                color={isHovered ? "#fff6d8" : "#ffd36f"}
                phase={i * 0.7}
                strong={isHovered}
              />
              <PulseRing
                position={[v.x, TOP_Y + 0.056, v.z]}
                inner={0.06}
                outer={0.12}
                color="#fff6d8"
                phase={i * 0.7}
              />
              {isHovered && (
                <GhostSettlement
                  x={v.x}
                  z={v.z}
                  meta={meta}
                  city={targets.command === "build_city"}
                />
              )}
              <mesh
                position={[v.x, TOP_Y + 0.55, v.z]}
                onClick={(e) => handleClick(e, id)}
                onPointerOver={(e) => {
                  e.stopPropagation();
                  setHovered(id);
                  setCursor(true);
                }}
                onPointerOut={() => {
                  setHovered((cur) => (cur === id ? null : cur));
                  setCursor(false);
                }}
              >
                <sphereGeometry args={[0.42, 12, 10]} />
                <meshBasicMaterial transparent opacity={0} depthWrite={false} />
              </mesh>
            </group>
          );
        })}
      </group>
    );
  }

  if (targets.kind === "edge") {
    return (
      <group>
        {targets.ids.map((id, i) => {
          const edge = board.edges[id];
          if (!edge) return null;
          const a = board.vertices[edge.a];
          const b = board.vertices[edge.b];
          const dx = b.x - a.x;
          const dz = b.z - a.z;
          const length = Math.hypot(dx, dz);
          const angle = -Math.atan2(dz, dx);
          const mx = (a.x + b.x) / 2;
          const mz = (a.z + b.z) / 2;
          const isHovered = hovered === id;
          return (
            <group key={`target-e-${id}`}>
              {!isHovered && (
                <PulseRing
                  position={[mx, TOP_Y + 0.05, mz]}
                  inner={0.07}
                  outer={0.16}
                  color="#ffd36f"
                  phase={i * 0.4}
                />
              )}
              <mesh position={[mx, TOP_Y + 0.1, mz]} rotation={[0, angle, 0]} raycast={NO_RAYCAST}>
                <boxGeometry args={[length * 0.72, 0.055, 0.14]} />
                <meshBasicMaterial
                  color={isHovered ? "#fff3cf" : "#ffd36f"}
                  transparent
                  opacity={isHovered ? 0.95 : 0.62}
                  depthWrite={false}
                  toneMapped={false}
                />
              </mesh>
              {isHovered && <GhostRoad ax={a.x} az={a.z} bx={b.x} bz={b.z} meta={meta} />}
              <mesh
                position={[mx, TOP_Y + 0.62, mz]}
                rotation={[0, angle, 0]}
                onClick={(e) => handleClick(e, id)}
                onPointerOver={(e) => {
                  e.stopPropagation();
                  setHovered(id);
                  setCursor(true);
                }}
                onPointerOut={() => {
                  setHovered((cur) => (cur === id ? null : cur));
                  setCursor(false);
                }}
              >
                <boxGeometry args={[length * 0.92, 1.0, 0.4]} />
                <meshBasicMaterial transparent opacity={0} depthWrite={false} />
              </mesh>
            </group>
          );
        })}
      </group>
    );
  }

  // Robber destinations: whole hexes.
  return (
    <group>
      {targets.ids.map((id, i) => {
        const hex = board.hexes[id];
        if (!hex) return null;
        const isHovered = hovered === id;
        return (
          <group key={`target-h-${id}`}>
            <PulseRing
              position={[hex.x, TOP_Y + 0.05, hex.z]}
              inner={0.52}
              outer={0.64}
              color={isHovered ? "#ffd9a8" : "#f08a67"}
              phase={i * 0.5}
              strong={isHovered}
            />
            <PulseRing
              position={[hex.x, TOP_Y + 0.054, hex.z]}
              inner={0.28}
              outer={0.34}
              color="#ffe7bd"
              phase={i * 0.5 + 0.8}
              strong={isHovered}
            />
            <mesh
              position={[hex.x, TOP_Y + 0.72, hex.z]}
              onClick={(e) => handleClick(e, id)}
              onPointerOver={(e) => {
                e.stopPropagation();
                setHovered(id);
                setCursor(true);
              }}
              onPointerOut={() => {
                setHovered((cur) => (cur === id ? null : cur));
                setCursor(false);
              }}
            >
              <cylinderGeometry args={[0.82, 0.82, 1.35, 6]} />
              <meshBasicMaterial transparent opacity={0} depthWrite={false} />
            </mesh>
          </group>
        );
      })}
    </group>
  );
}

interface CameraHome {
  pos: [number, number, number];
  target: [number, number, number];
  fov: number;
}

/** Constrained orbit camera with responsive framing and smooth recentering. */
function CameraRig({ showcase, resetSignal }: { showcase: boolean; resetSignal: number }) {
  const camera = useThree((state) => state.camera) as THREE.PerspectiveCamera;
  const size = useThree((state) => state.size);
  const controls = useThree((state) => state.controls) as unknown as {
    target: THREE.Vector3;
    update: () => void;
  } | null;

  const portrait = size.width / size.height < 0.86;
  const home: CameraHome = useMemo(() => {
    if (showcase) {
      return { pos: [0, 12.6, 14.3], target: [0, 0.05, 0.55], fov: 34 };
    }
    if (portrait) {
      return { pos: [0, 26.2, 24.0], target: [0, 0, 0.85], fov: 38 };
    }
    return { pos: [0, 13.9, 15.7], target: [0, 0.0, 0.82], fov: 34 };
  }, [portrait, showcase]);

  const anim = useRef<{
    start: number;
    fromPos: THREE.Vector3;
    fromTarget: THREE.Vector3;
    toPos: THREE.Vector3;
    toTarget: THREE.Vector3;
    fov: number;
  } | null>(null);
  const homeKey = `${home.pos.join(",")}|${home.target.join(",")}|${home.fov}|${controls ? "c" : "n"}`;
  const lastHomeKey = useRef<string>("");
  const lastReset = useRef(resetSignal);

  const snapToHome = useCallback(() => {
    camera.position.set(...home.pos);
    if (camera.isPerspectiveCamera) {
      camera.fov = home.fov;
      camera.updateProjectionMatrix();
    }
    if (controls) {
      controls.target.set(...home.target);
      controls.update();
    } else {
      camera.lookAt(...home.target);
    }
  }, [camera, controls, home]);

  useEffect(() => {
    // Snap on first mount and whenever the layout breakpoint changes.
    if (lastHomeKey.current === homeKey) return;
    lastHomeKey.current = homeKey;
    anim.current = null;
    snapToHome();
  }, [homeKey, snapToHome]);

  useEffect(() => {
    if (resetSignal === lastReset.current) return;
    lastReset.current = resetSignal;
    if (!controls) return;
    anim.current = {
      start: -1,
      fromPos: camera.position.clone(),
      fromTarget: controls.target.clone(),
      toPos: new THREE.Vector3(...home.pos),
      toTarget: new THREE.Vector3(...home.target),
      fov: home.fov,
    };
  }, [resetSignal, controls, camera, home]);

  useFrame(({ clock }) => {
    const a = anim.current;
    if (!a || !controls) return;
    if (a.start < 0) a.start = clock.elapsedTime;
    const t = Math.min(1, (clock.elapsedTime - a.start) / 0.7);
    const ease = t * t * (3 - 2 * t);
    camera.position.lerpVectors(a.fromPos, a.toPos, ease);
    controls.target.lerpVectors(a.fromTarget, a.toTarget, ease);
    if (camera.isPerspectiveCamera) {
      camera.fov = THREE.MathUtils.lerp(camera.fov, a.fov, 0.2);
      camera.updateProjectionMatrix();
    }
    controls.update();
    if (t >= 1) {
      camera.position.copy(a.toPos);
      controls.target.copy(a.toTarget);
      if (camera.isPerspectiveCamera) {
        camera.fov = a.fov;
        camera.updateProjectionMatrix();
      }
      controls.update();
      anim.current = null;
    }
  });

  return null;
}

/**
 * The whole diorama: table, sea, island tiles, harbors, pieces, dice, lights,
 * camera. Used both as the live game board and as an auto-rotating showcase
 * behind the landing and lobby screens.
 */
export function BoardScene({
  board,
  showcase = false,
  view,
  events,
  eventSeq = 0,
  targets,
  onTarget,
  resetSignal = 0,
}: BoardSceneProps) {
  const isCoarse = typeof window !== "undefined" && window.matchMedia("(pointer: coarse)").matches;
  const shadowSize = isCoarse ? 1024 : 2048;
  return (
    <>
      <ambientLight intensity={0.62} color="#fff1dc" />
      <hemisphereLight args={["#d6efe9", "#5c3e27", 0.58]} />
      <directionalLight
        position={[6.5, 12.5, 7.5]}
        intensity={2.05}
        color="#fff0d2"
        castShadow
        shadow-mapSize-width={shadowSize}
        shadow-mapSize-height={shadowSize}
        shadow-camera-left={-8.5}
        shadow-camera-right={8.5}
        shadow-camera-top={8.5}
        shadow-camera-bottom={-8.5}
        shadow-camera-near={1}
        shadow-camera-far={32}
        shadow-bias={-0.0004}
        shadow-normalBias={0.03}
        shadow-radius={3}
      />
      <directionalLight position={[-7, 6.5, -6.5]} intensity={0.5} color="#9fd8d2" />
      <pointLight position={[0, 6, 3]} intensity={0.35} distance={16} color="#ffd9a0" />

      <TableAndSea />
      <group>
        {board.hexes.map((hex) => (
          <HexTile key={hex.id} hex={hex} />
        ))}
      </group>
      <Harbors board={board} />

      {!showcase && view && <PiecesLayer board={board} view={view} />}
      {!showcase && view && targets && onTarget && (
        <TargetMarkers board={board} view={view} targets={targets} onTarget={onTarget} />
      )}
      {!showcase && view && <DiceSet dice={view.dice} events={events} eventSeq={eventSeq} />}

      <OrbitControls
        makeDefault
        enablePan={false}
        enableDamping
        dampingFactor={0.08}
        rotateSpeed={0.58}
        zoomSpeed={0.68}
        enableRotate={!showcase}
        enableZoom={!showcase}
        autoRotate={showcase}
        autoRotateSpeed={0.5}
        minDistance={showcase ? 8 : 8.5}
        maxDistance={showcase ? 30 : 24}
        minPolarAngle={0.28}
        maxPolarAngle={1.24}
      />
      <CameraRig showcase={showcase} resetSignal={resetSignal} />
    </>
  );
}
