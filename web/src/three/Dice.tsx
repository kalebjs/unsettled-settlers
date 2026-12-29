import { Outlines, RoundedBox } from "@react-three/drei";
import { useFrame } from "@react-three/fiber";
import { useEffect, useMemo, useRef, useState } from "react";
import * as THREE from "three";
import type { Event as GameEvent } from "@/protocol/game.gen";
import { NO_RAYCAST } from "./util";

/** Shared layout for the dice tray and the two dice resting on it. */
export const DICE_TRAY = { x: 0.75, y: -0.17, z: 4.98, topY: -0.122 };
export const DICE_BASE: [number, number, number][] = [
  [DICE_TRAY.x - 0.33, DICE_TRAY.topY + 0.3, DICE_TRAY.z - 0.04],
  [DICE_TRAY.x + 0.33, DICE_TRAY.topY + 0.3, DICE_TRAY.z + 0.04],
];

const DIE_SIZE = 0.56;
const HALF = DIE_SIZE / 2;
const PIP_SPACING = 0.112;
const PIP_RADIUS = 0.039;
const PIP_OFFSET = HALF + 0.003;

const PIP_LAYOUT: Record<number, [number, number][]> = {
  1: [[0, 0]],
  2: [
    [-1, -1],
    [1, 1],
  ],
  3: [
    [-1, -1],
    [0, 0],
    [1, 1],
  ],
  4: [
    [-1, -1],
    [-1, 1],
    [1, -1],
    [1, 1],
  ],
  5: [
    [-1, -1],
    [-1, 1],
    [0, 0],
    [1, -1],
    [1, 1],
  ],
  6: [
    [-1, -1],
    [-1, 0],
    [-1, 1],
    [1, -1],
    [1, 0],
    [1, 1],
  ],
};

type Axis = "x" | "y" | "z";

/** Standard die: 1 on top, 6 underneath, opposite faces sum to seven. */
const FACES: { value: number; normal: [number, number, number]; axis: [Axis, Axis] }[] = [
  { value: 1, normal: [0, 1, 0], axis: ["x", "z"] },
  { value: 6, normal: [0, -1, 0], axis: ["x", "z"] },
  { value: 2, normal: [1, 0, 0], axis: ["z", "y"] },
  { value: 5, normal: [-1, 0, 0], axis: ["z", "y"] },
  { value: 3, normal: [0, 0, 1], axis: ["x", "y"] },
  { value: 4, normal: [0, 0, -1], axis: ["x", "y"] },
];

const AXIS_VECTORS: Record<Axis, THREE.Vector3> = {
  x: new THREE.Vector3(1, 0, 0),
  y: new THREE.Vector3(0, 1, 0),
  z: new THREE.Vector3(0, 0, 1),
};

function quaternionForValue(value: number, yaw: number): THREE.Quaternion {
  const q = new THREE.Quaternion();
  switch (value) {
    case 1:
      break;
    case 2:
      q.setFromAxisAngle(new THREE.Vector3(0, 0, 1), Math.PI / 2);
      break;
    case 3:
      q.setFromAxisAngle(new THREE.Vector3(1, 0, 0), -Math.PI / 2);
      break;
    case 4:
      q.setFromAxisAngle(new THREE.Vector3(1, 0, 0), Math.PI / 2);
      break;
    case 5:
      q.setFromAxisAngle(new THREE.Vector3(0, 0, 1), -Math.PI / 2);
      break;
    case 6:
      q.setFromAxisAngle(new THREE.Vector3(1, 0, 0), Math.PI);
      break;
  }
  q.multiply(new THREE.Quaternion().setFromAxisAngle(new THREE.Vector3(0, 1, 0), yaw));
  return q;
}

interface RollRequest {
  id: number;
  value: number;
  yaw: number;
}

interface DieProps {
  index: number;
  bodyColor: string;
  pipColor: string;
  initialValue: number;
  roll: RollRequest | null;
}

interface DieRuntime {
  fromPos: THREE.Vector3;
  fromQuat: THREE.Quaternion;
  targetQuat: THREE.Quaternion;
  startTime: number | null;
  rolling: boolean;
  yaw: number;
}

/**
 * One chunky die. Pips are real little raised spheres on each face, so the
 * die reads crisply even in extreme close-up. Rolling is cosmetic: the server
 * already decided the result, and the tween settles on that exact face.
 */
function Die({ index, bodyColor, pipColor, initialValue, roll }: DieProps) {
  const group = useRef<THREE.Group>(null);
  const lastRollId = useRef(0);
  const spinAxis = useMemo(() => new THREE.Vector3(0.4 + index * 0.2, 1, 0.3).normalize(), [index]);
  const base = DICE_BASE[index] ?? DICE_BASE[0];
  const runtime = useRef<DieRuntime>({
    fromPos: new THREE.Vector3(base[0], base[1], base[2]),
    fromQuat: quaternionForValue(initialValue, index * 0.7),
    targetQuat: quaternionForValue(initialValue, index * 0.7),
    startTime: null,
    rolling: false,
    yaw: index * 0.7,
  });

  // A new roll request starts the tween from the die's current pose.
  useEffect(() => {
    const g = group.current;
    if (!roll || !g || roll.id === lastRollId.current) return;
    lastRollId.current = roll.id;
    const rt = runtime.current;
    rt.fromQuat.copy(g.quaternion);
    rt.fromPos.copy(g.position);
    rt.targetQuat.copy(quaternionForValue(roll.value, roll.yaw));
    rt.yaw = roll.yaw;
    rt.startTime = null;
    rt.rolling = true;
  }, [roll]);

  useFrame(({ clock }) => {
    const g = group.current;
    if (!g) return;
    const rt = runtime.current;
    if (!rt.rolling) return;
    if (rt.startTime === null) rt.startTime = clock.elapsedTime;
    const duration = 1.2;
    const t = Math.min(1, (clock.elapsedTime - rt.startTime) / duration);
    const settle = Math.min(1, Math.max(0, (t - 0.3) / 0.7));
    const settleEase = settle * settle * (3 - 2 * settle);

    const bounce = Math.abs(Math.sin(t * Math.PI * 3)) * (1 - t) * 1.45;
    const wobbleX = Math.sin(t * Math.PI * 2.2 + index) * 0.16 * (1 - t);
    const wobbleZ = Math.cos(t * Math.PI * 1.8 + index * 2) * 0.13 * (1 - t);
    g.position.set(base[0] + wobbleX, base[1] + bounce, base[2] + wobbleZ);

    const spin = new THREE.Quaternion().setFromAxisAngle(
      spinAxis,
      t * Math.PI * 2 * (4.2 + index * 0.8),
    );
    const tumble = new THREE.Quaternion().setFromEuler(
      new THREE.Euler(t * Math.PI * 3.2, t * Math.PI * 2.1, t * Math.PI * 2.6),
    );
    const qSpin = rt.fromQuat.clone().multiply(tumble).multiply(spin);
    g.quaternion.copy(qSpin).slerp(rt.targetQuat, settleEase);
    if (t >= 1) {
      g.position.set(base[0], base[1], base[2]);
      g.quaternion.copy(rt.targetQuat);
      rt.rolling = false;
    }
  });

  return (
    <group ref={group} position={base} quaternion={runtime.current.fromQuat}>
      <RoundedBox
        args={[DIE_SIZE, DIE_SIZE, DIE_SIZE]}
        radius={0.11}
        smoothness={4}
        castShadow
        receiveShadow
        raycast={NO_RAYCAST}
      >
        <meshStandardMaterial color={bodyColor} roughness={0.4} metalness={0.02} />
        <Outlines thickness={0.02} color="#2a1b12" opacity={0.55} transparent />
      </RoundedBox>
      {FACES.map((face) => {
        // Flat painted pips, flush with the face — not protruding spheres.
        const normal = new THREE.Vector3(...face.normal);
        const quaternion = new THREE.Quaternion().setFromUnitVectors(
          new THREE.Vector3(0, 0, 1),
          normal,
        );
        return PIP_LAYOUT[face.value].map(([u, v], i) => {
          const pos = normal.clone().multiplyScalar(PIP_OFFSET);
          pos.addScaledVector(AXIS_VECTORS[face.axis[0]], u * PIP_SPACING);
          pos.addScaledVector(AXIS_VECTORS[face.axis[1]], v * PIP_SPACING);
          return (
            <mesh
              key={`${face.value}-${i}`}
              position={pos}
              quaternion={quaternion}
              raycast={NO_RAYCAST}
            >
              <circleGeometry args={[PIP_RADIUS, 20]} />
              <meshBasicMaterial color={pipColor} toneMapped={false} />
            </mesh>
          );
        });
      })}
    </group>
  );
}

interface DiceSetProps {
  dice: number[] | undefined;
  events: GameEvent[] | undefined;
  eventSeq: number;
}

/** The dice tray and both dice, floating just off the island's front shore. */
export function DiceSet({ dice, events, eventSeq }: DiceSetProps) {
  const values: [number, number] = [dice?.[0] ?? 1, dice?.[1] ?? 1];
  const [roll, setRoll] = useState<{
    id: number;
    values: [number, number];
    yaws: [number, number];
  } | null>(null);
  const rollCounter = useRef(0);

  useEffect(() => {
    if (!events || eventSeq === 0) return;
    const event = events.find(
      (item) => item.type === "roll" && item.dice && item.dice.length === 2,
    );
    if (!event?.dice || event.dice.length < 2) return;
    rollCounter.current += 1;
    setRoll({
      id: rollCounter.current,
      values: [event.dice[0], event.dice[1]],
      yaws: [(Math.random() - 0.5) * 1.6, (Math.random() - 0.5) * 1.6 + 0.8],
    });
  }, [events, eventSeq]);

  return (
    <group>
      {/* Wooden tray with a teal felt inlay */}
      <mesh
        position={[DICE_TRAY.x, DICE_TRAY.y, DICE_TRAY.z]}
        castShadow
        receiveShadow
        raycast={NO_RAYCAST}
      >
        <cylinderGeometry args={[1.02, 1.06, 0.09, 48]} />
        <meshStandardMaterial color="#7b4f30" roughness={0.75} />
      </mesh>
      <mesh
        position={[DICE_TRAY.x, DICE_TRAY.topY - 0.004, DICE_TRAY.z]}
        rotation={[-Math.PI / 2, 0, 0]}
        raycast={NO_RAYCAST}
      >
        <circleGeometry args={[0.86, 48]} />
        <meshStandardMaterial color="#1d5a5c" roughness={0.92} />
      </mesh>
      <mesh
        position={[DICE_TRAY.x, DICE_TRAY.topY + 0.004, DICE_TRAY.z]}
        rotation={[Math.PI / 2, 0, 0]}
        raycast={NO_RAYCAST}
      >
        <torusGeometry args={[1.0, 0.06, 10, 64]} />
        <meshStandardMaterial color="#55341f" roughness={0.72} />
      </mesh>
      <mesh
        position={[DICE_TRAY.x, DICE_TRAY.topY, DICE_TRAY.z]}
        rotation={[Math.PI / 2, 0, 0]}
        raycast={NO_RAYCAST}
      >
        <torusGeometry args={[0.85, 0.018, 8, 64]} />
        <meshStandardMaterial color="#e6b75c" roughness={0.4} metalness={0.3} />
      </mesh>
      {/* A little gold compass star in the felt */}
      <mesh
        position={[DICE_TRAY.x, DICE_TRAY.topY + 0.002, DICE_TRAY.z - 0.46]}
        rotation={[-Math.PI / 2, 0, 0]}
        raycast={NO_RAYCAST}
      >
        <ringGeometry args={[0.09, 0.125, 24]} />
        <meshStandardMaterial color="#e6b75c" roughness={0.5} transparent opacity={0.55} />
      </mesh>
      <Die
        index={0}
        bodyColor="#fff6e3"
        pipColor="#33251b"
        initialValue={values[0]}
        roll={roll ? { id: roll.id, value: roll.values[0], yaw: roll.yaws[0] } : null}
      />
      <Die
        index={1}
        bodyColor="#e8684c"
        pipColor="#fff4df"
        initialValue={values[1]}
        roll={roll ? { id: roll.id, value: roll.values[1], yaw: roll.yaws[1] } : null}
      />
    </group>
  );
}
