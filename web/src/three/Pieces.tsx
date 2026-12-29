import { Outlines, RoundedBox } from "@react-three/drei";
import { useFrame } from "@react-three/fiber";
import { useEffect, useRef } from "react";
import * as THREE from "three";
import { PLAYER_COLOR_META } from "@/lib/theme";
import type { PlayerColor } from "@/protocol/game.gen";
import { TOP_Y } from "./textures";

function usePiecePop(ref: React.RefObject<THREE.Group | null>, baseScale = 1, duration = 0.5) {
  const started = useRef<number | null>(null);
  useFrame(({ clock }) => {
    const group = ref.current;
    if (!group) return;
    if (started.current === null) {
      started.current = clock.elapsedTime;
      group.scale.setScalar(0.001);
      return;
    }
    const t = Math.min(1, (clock.elapsedTime - started.current) / duration);
    const c1 = 1.70158;
    const c3 = c1 + 1;
    const eased = 1 + c3 * (t - 1) ** 3 + c1 * (t - 1) ** 2;
    group.scale.setScalar(Math.max(0.001, eased * baseScale));
  });
}

const OUTLINE = "#13201f";

interface RoadProps {
  ax: number;
  az: number;
  bx: number;
  bz: number;
  color: PlayerColor;
}

/** A low, beveled wooden road bar with a painted top and dark stained edge. */
export function RoadPiece({ ax, az, bx, bz, color }: RoadProps) {
  const ref = useRef<THREE.Group>(null);
  usePiecePop(ref, 1, 0.42);
  const meta = PLAYER_COLOR_META[color] ?? PLAYER_COLOR_META.crimson;
  const dx = bx - ax;
  const dz = bz - az;
  const length = Math.hypot(dx, dz);
  const midX = (ax + bx) / 2;
  const midZ = (az + bz) / 2;
  const angle = -Math.atan2(dz, dx);
  return (
    <group ref={ref} position={[midX, TOP_Y + 0.045, midZ]} rotation={[0, angle, 0]}>
      {/* Stained lower rim gives the bar weight without a cartoon outline. */}
      <RoundedBox
        args={[length - 0.17, 0.06, 0.25]}
        radius={0.028}
        smoothness={3}
        position={[0, 0, 0]}
        castShadow
        receiveShadow
      >
        <meshStandardMaterial color={meta.dark} roughness={0.72} />
      </RoundedBox>
      {/* Painted top plank, narrower than the rim so it reads as beveled wood. */}
      <RoundedBox
        args={[length - 0.22, 0.072, 0.19]}
        radius={0.034}
        smoothness={4}
        position={[0, 0.045, 0]}
        castShadow
        receiveShadow
      >
        <meshStandardMaterial color={meta.hex} roughness={0.42} metalness={0.02} />
      </RoundedBox>
      {/* Two faint carved grain lines along the top face. */}
      {[-0.04, 0.04].map((z) => (
        <mesh key={z} position={[0, 0.083, z]} raycast={() => null}>
          <boxGeometry args={[length - 0.4, 0.006, 0.012]} />
          <meshBasicMaterial color={meta.dark} transparent opacity={0.32} toneMapped={false} />
        </mesh>
      ))}
    </group>
  );
}

interface SettlementProps {
  x: number;
  z: number;
  color: PlayerColor;
}

/** A cozy little cottage: the classic settlement piece. */
export function SettlementPiece({ x, z, color }: SettlementProps) {
  const ref = useRef<THREE.Group>(null);
  usePiecePop(ref);
  const meta = PLAYER_COLOR_META[color] ?? PLAYER_COLOR_META.crimson;
  return (
    <group ref={ref} position={[x, TOP_Y, z]}>
      <RoundedBox
        args={[0.36, 0.33, 0.36]}
        radius={0.07}
        smoothness={3}
        position={[0, 0.165, 0]}
        castShadow
        receiveShadow
      >
        <meshStandardMaterial color={meta.hex} roughness={0.48} metalness={0.02} />
        <Outlines thickness={0.024} color={OUTLINE} opacity={0.65} transparent />
      </RoundedBox>
      <mesh position={[0, 0.43, 0]} rotation={[0, Math.PI / 4, 0]} castShadow>
        <coneGeometry args={[0.315, 0.27, 4]} />
        <meshStandardMaterial color={meta.dark} roughness={0.6} flatShading />
        <Outlines thickness={0.026} color={OUTLINE} opacity={0.65} transparent />
      </mesh>
      {/* Chimney */}
      <mesh position={[0.105, 0.5, -0.07]} castShadow>
        <boxGeometry args={[0.065, 0.15, 0.065]} />
        <meshStandardMaterial color="#f4e3c2" roughness={0.75} />
      </mesh>
      {/* Door and a warm little window */}
      <mesh position={[0, 0.13, 0.183]} raycast={() => null}>
        <boxGeometry args={[0.095, 0.145, 0.02]} />
        <meshStandardMaterial color="#3a2a1c" roughness={0.8} />
      </mesh>
      <mesh position={[0.105, 0.22, 0.184]} raycast={() => null}>
        <boxGeometry args={[0.055, 0.06, 0.02]} />
        <meshStandardMaterial
          color="#ffd77a"
          emissive="#f2a93a"
          emissiveIntensity={0.55}
          roughness={0.4}
        />
      </mesh>
      {/* Stone step */}
      <mesh position={[0, 0.015, 0.2]} castShadow receiveShadow raycast={() => null}>
        <boxGeometry args={[0.2, 0.05, 0.1]} />
        <meshStandardMaterial color="#cdb58f" roughness={0.85} />
      </mesh>
    </group>
  );
}

/** A walled town with a tower: the city upgrade. */
export function CityPiece({ x, z, color }: CityProps) {
  const ref = useRef<THREE.Group>(null);
  usePiecePop(ref);
  const meta = PLAYER_COLOR_META[color] ?? PLAYER_COLOR_META.crimson;
  return (
    <group ref={ref} position={[x, TOP_Y, z]}>
      {/* Main hall */}
      <RoundedBox
        args={[0.5, 0.31, 0.4]}
        radius={0.07}
        smoothness={3}
        position={[0.04, 0.155, 0]}
        castShadow
        receiveShadow
      >
        <meshStandardMaterial color={meta.hex} roughness={0.48} metalness={0.02} />
        <Outlines thickness={0.024} color={OUTLINE} opacity={0.65} transparent />
      </RoundedBox>
      {/* Tower */}
      <RoundedBox
        args={[0.21, 0.5, 0.21]}
        radius={0.055}
        smoothness={3}
        position={[-0.16, 0.4, -0.07]}
        castShadow
        receiveShadow
      >
        <meshStandardMaterial color={meta.hex} roughness={0.48} metalness={0.02} />
        <Outlines thickness={0.024} color={OUTLINE} opacity={0.65} transparent />
      </RoundedBox>
      {/* Roofs */}
      <mesh position={[0.06, 0.45, 0.01]} rotation={[0, Math.PI / 4, 0]} castShadow>
        <coneGeometry args={[0.36, 0.27, 4]} />
        <meshStandardMaterial color={meta.dark} roughness={0.58} flatShading />
        <Outlines thickness={0.026} color={OUTLINE} opacity={0.65} transparent />
      </mesh>
      <mesh position={[-0.16, 0.755, -0.07]} rotation={[0, Math.PI / 4, 0]} castShadow>
        <coneGeometry args={[0.19, 0.23, 4]} />
        <meshStandardMaterial color={meta.dark} roughness={0.58} flatShading />
        <Outlines thickness={0.026} color={OUTLINE} opacity={0.65} transparent />
      </mesh>
      {/* Door */}
      <mesh position={[0.08, 0.12, 0.203]} raycast={() => null}>
        <boxGeometry args={[0.105, 0.16, 0.02]} />
        <meshStandardMaterial color="#392a1c" roughness={0.8} />
      </mesh>
      {/* Lit windows */}
      <mesh position={[0.21, 0.21, 0.204]} raycast={() => null}>
        <boxGeometry args={[0.06, 0.07, 0.02]} />
        <meshStandardMaterial
          color="#ffd77a"
          emissive="#f2a93a"
          emissiveIntensity={0.6}
          roughness={0.4}
        />
      </mesh>
      <mesh position={[-0.16, 0.52, 0.042]} raycast={() => null}>
        <boxGeometry args={[0.065, 0.09, 0.02]} />
        <meshStandardMaterial
          color="#ffd77a"
          emissive="#f2a93a"
          emissiveIntensity={0.65}
          roughness={0.4}
        />
      </mesh>
      {/* Flag pennant */}
      <mesh position={[-0.16, 0.93, -0.07]} raycast={() => null}>
        <cylinderGeometry args={[0.012, 0.012, 0.13, 6]} />
        <meshStandardMaterial color="#f4e3c2" roughness={0.6} />
      </mesh>
      <mesh position={[-0.095, 0.955, -0.07]} rotation={[0, 0, -Math.PI / 2]} raycast={() => null}>
        <coneGeometry args={[0.055, 0.13, 3]} />
        <meshStandardMaterial
          color="#f2b441"
          emissive="#d08e24"
          emissiveIntensity={0.2}
          roughness={0.5}
        />
      </mesh>
      {/* Stone plinth */}
      <RoundedBox
        args={[0.62, 0.08, 0.52]}
        radius={0.06}
        smoothness={2}
        position={[0.02, 0.01, 0]}
        receiveShadow
        raycast={() => null}
      >
        <meshStandardMaterial color="#cdb58f" roughness={0.85} />
      </RoundedBox>
    </group>
  );
}

interface CityProps {
  x: number;
  z: number;
  color: PlayerColor;
}

interface RobberProps {
  hexX: number;
  hexZ: number;
}

/** The robber: a cloaked little figure with a pale mask and gold clasp. */
export function RobberPiece({ hexX, hexZ }: RobberProps) {
  const ref = useRef<THREE.Group>(null);
  const target = useRef(new THREE.Vector3(hexX + 0.29, TOP_Y, hexZ + 0.31));
  const from = useRef(target.current.clone());
  const started = useRef<number | null>(null);
  const initialized = useRef(false);

  useEffect(() => {
    const next = new THREE.Vector3(hexX + 0.29, TOP_Y, hexZ + 0.31);
    const group = ref.current;
    if (!initialized.current && group) {
      group.position.copy(next);
      from.current.copy(next);
      initialized.current = true;
    } else if (group) {
      from.current.copy(group.position);
      from.current.y = TOP_Y;
      started.current = null;
    }
    target.current.copy(next);
  }, [hexX, hexZ]);

  useFrame(({ clock }) => {
    const group = ref.current;
    if (!group) return;
    if (started.current === null) started.current = clock.elapsedTime;
    const t = Math.min(1, (clock.elapsedTime - started.current) / 0.55);
    const eased = t < 0.5 ? 4 * t ** 3 : 1 - (-2 * t + 2) ** 3 / 2;
    group.position.lerpVectors(from.current, target.current, eased);
    group.position.y = TOP_Y + Math.sin(t * Math.PI) * 0.72;
    group.rotation.y = Math.sin(t * Math.PI) * 0.5;
  });

  return (
    <group ref={ref} position={[hexX + 0.29, TOP_Y, hexZ + 0.31]} scale={1.06}>
      <mesh position={[0, 0.035, 0]} castShadow receiveShadow>
        <cylinderGeometry args={[0.17, 0.19, 0.07, 18]} />
        <meshStandardMaterial color="#2a2133" roughness={0.7} />
        <Outlines thickness={0.02} color="#100b17" opacity={0.7} transparent />
      </mesh>
      <mesh position={[0, 0.27, 0]} castShadow>
        <coneGeometry args={[0.235, 0.44, 14]} />
        <meshStandardMaterial color="#40304f" roughness={0.62} />
        <Outlines thickness={0.025} color="#120c19" opacity={0.7} transparent />
      </mesh>
      {/* Shoulder cape */}
      <mesh position={[0, 0.46, 0]} rotation={[Math.PI, 0, 0]} castShadow>
        <coneGeometry args={[0.2, 0.2, 12]} />
        <meshStandardMaterial color="#4b3960" roughness={0.65} />
      </mesh>
      {/* Pale mask face */}
      <mesh position={[0, 0.57, 0.06]} castShadow>
        <sphereGeometry args={[0.115, 20, 16]} />
        <meshStandardMaterial color="#f0d7b0" roughness={0.55} />
      </mesh>
      {/* Hood */}
      <mesh position={[0, 0.635, 0.005]} castShadow>
        <sphereGeometry args={[0.15, 20, 16, 0, Math.PI * 2, 0, Math.PI * 0.62]} />
        <meshStandardMaterial color="#33263f" roughness={0.7} side={THREE.DoubleSide} />
      </mesh>
      {/* Eyes */}
      <mesh position={[-0.045, 0.585, 0.165]} raycast={() => null}>
        <sphereGeometry args={[0.018, 10, 10]} />
        <meshStandardMaterial color="#1a1320" roughness={0.4} />
      </mesh>
      <mesh position={[0.045, 0.585, 0.165]} raycast={() => null}>
        <sphereGeometry args={[0.018, 10, 10]} />
        <meshStandardMaterial color="#1a1320" roughness={0.4} />
      </mesh>
      {/* Gold clasp */}
      <mesh position={[0, 0.36, 0.16]} raycast={() => null}>
        <sphereGeometry args={[0.036, 12, 12]} />
        <meshStandardMaterial
          color="#f2b441"
          roughness={0.35}
          metalness={0.5}
          emissive="#a56b14"
          emissiveIntensity={0.25}
        />
      </mesh>
    </group>
  );
}
