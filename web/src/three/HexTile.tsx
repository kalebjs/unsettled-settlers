import type { ThreeEvent } from "@react-three/fiber";
import { useMemo } from "react";
import { TERRAIN_META } from "@/lib/theme";
import type { Hex } from "@/protocol/board.gen";
import { numberTokenTexture, TOP_Y } from "./textures";
import { hash01, hashRange, NO_RAYCAST } from "./util";

interface TerrainPropsProps {
  hex: Hex;
}

/** Hand-crafted low-poly props for each terrain, arranged around the token. */
function TerrainProps({ hex }: TerrainPropsProps) {
  const id = hex.id;
  switch (hex.terrain) {
    case "forest": {
      const spots = [
        { a: 18, r: 0.62, s: 1.02 },
        { a: 100, r: 0.68, s: 0.84 },
        { a: 196, r: 0.64, s: 1.08 },
        { a: 282, r: 0.66, s: 0.9 },
      ];
      return (
        <group>
          {spots.map((spot, i) => (
            <PineTree
              key={i}
              x={Math.cos((spot.a * Math.PI) / 180) * spot.r}
              z={Math.sin((spot.a * Math.PI) / 180) * spot.r}
              scale={spot.s * hashRange(id, i, 2, 0.92, 1.06)}
              rotation={hashRange(id, i, 3, 0, Math.PI * 2)}
            />
          ))}
          {/* A little mossy boulder */}
          <mesh
            position={[-0.42, 0.04, 0.36]}
            scale={[0.18, 0.1, 0.15]}
            castShadow
            raycast={NO_RAYCAST}
          >
            <dodecahedronGeometry args={[1, 0]} />
            <meshStandardMaterial color="#7c8a7a" roughness={0.9} flatShading />
          </mesh>
        </group>
      );
    }
    case "pasture": {
      const sheep = [
        { a: 32, r: 0.62, s: 1.0, rot: 0.4 },
        { a: 150, r: 0.64, s: 0.88, rot: 2.2 },
        { a: 255, r: 0.64, s: 1.08, rot: 4.1 },
      ];
      return (
        <group>
          {sheep.map((spot, i) => (
            <Sheep
              key={i}
              x={Math.cos((spot.a * Math.PI) / 180) * spot.r}
              z={Math.sin((spot.a * Math.PI) / 180) * spot.r}
              scale={spot.s}
              rotation={spot.rot + hashRange(id, i, 1, -0.3, 0.3)}
            />
          ))}
          {[
            [-0.58, 0.16, "#fff5dd"],
            [0.28, -0.6, "#ffd8c9"],
            [0.5, 0.42, "#fff5dd"],
            [-0.3, -0.58, "#ffe39a"],
            [0.03, 0.6, "#ffd8c9"],
          ].map(([fx, fz, color], i) => (
            <mesh key={i} position={[fx as number, 0.028, fz as number]} raycast={NO_RAYCAST}>
              <sphereGeometry args={[0.033, 7, 6]} />
              <meshStandardMaterial color={color as string} roughness={0.7} />
            </mesh>
          ))}
        </group>
      );
    }
    case "fields": {
      const angles = [10, 42, 78, 112, 146, 180, 216, 250, 286, 320];
      return (
        <group>
          {angles.map((angle, i) => {
            const radius = 0.57 + (i % 3) * 0.055 + hash01(id, i, 4) * 0.03;
            const rad = (angle * Math.PI) / 180;
            return (
              <WheatCluster
                key={i}
                x={Math.cos(rad) * radius}
                z={Math.sin(rad) * radius}
                rotation={angle + hashRange(id, i, 5, -20, 20)}
                scale={hashRange(id, i, 6, 0.9, 1.1)}
              />
            );
          })}
        </group>
      );
    }
    case "hills": {
      return (
        <group>
          <ClayMound x={-0.34} z={0.25} scale={1.08} rotation={0.4} color="#c97a58" />
          <ClayMound x={0.34} z={-0.3} scale={0.9} rotation={2.4} color="#b96a4d" />
          <ClayMound x={0.46} z={0.38} scale={0.62} rotation={4.2} color="#d58a62" />
          {/* Stacked bricks */}
          <group position={[-0.44, 0, -0.38]} rotation={[0, 0.5, 0]} scale={0.95}>
            {[
              [-0.075, 0.045, 0],
              [0.075, 0.045, 0.02],
              [0, 0.125, 0.01],
              [0.03, 0.2, 0.02],
            ].map(([x, y, z], i) => (
              <mesh key={i} position={[x, y, z]} castShadow raycast={NO_RAYCAST}>
                <boxGeometry args={[0.14, 0.075, 0.09]} />
                <meshStandardMaterial
                  color={i % 2 === 0 ? "#e7a17b" : "#d98e68"}
                  roughness={0.82}
                />
              </mesh>
            ))}
          </group>
        </group>
      );
    }
    case "mountains": {
      return (
        <group>
          <MountainPeak x={-0.26} z={0.24} scale={1.0} rotation={0.2} />
          <MountainPeak x={0.38} z={0.26} scale={0.7} rotation={1.3} />
          <MountainPeak x={0.16} z={-0.44} scale={0.86} rotation={2.1} />
          {/* A little ore glint tucked near the foot */}
          <mesh
            position={[-0.5, 0.05, -0.34]}
            rotation={[0.2, 0.4, 0.1]}
            castShadow
            raycast={NO_RAYCAST}
          >
            <octahedronGeometry args={[0.07, 0]} />
            <meshStandardMaterial
              color="#f2b441"
              roughness={0.35}
              metalness={0.45}
              emissive="#7a4e10"
              emissiveIntensity={0.25}
              flatShading
            />
          </mesh>
        </group>
      );
    }
    case "desert": {
      // Keep the robber's corner (front-right) clear.
      return (
        <group>
          <mesh
            position={[-0.33, 0.01, 0.23]}
            scale={[0.42, 0.13, 0.3]}
            rotation={[0, 0.6, 0]}
            castShadow
            receiveShadow
            raycast={NO_RAYCAST}
          >
            <sphereGeometry args={[1, 14, 10]} />
            <meshStandardMaterial color="#ecd09a" roughness={0.92} flatShading />
          </mesh>
          <mesh
            position={[0.36, 0.01, -0.38]}
            scale={[0.27, 0.1, 0.23]}
            rotation={[0, 2.1, 0]}
            castShadow
            raycast={NO_RAYCAST}
          >
            <sphereGeometry args={[1, 12, 8]} />
            <meshStandardMaterial color="#e2c38b" roughness={0.92} flatShading />
          </mesh>
          {/* Cactus */}
          <group position={[-0.44, 0, -0.32]} scale={0.92}>
            <mesh position={[0, 0.12, 0]} castShadow raycast={NO_RAYCAST}>
              <capsuleGeometry args={[0.045, 0.16, 4, 8]} />
              <meshStandardMaterial color="#5e8d6a" roughness={0.8} />
            </mesh>
            <mesh
              position={[-0.09, 0.14, 0]}
              rotation={[0, 0, Math.PI / 2]}
              castShadow
              raycast={NO_RAYCAST}
            >
              <capsuleGeometry args={[0.03, 0.09, 4, 8]} />
              <meshStandardMaterial color="#5e8d6a" roughness={0.8} />
            </mesh>
            <mesh position={[-0.14, 0.21, 0]} castShadow raycast={NO_RAYCAST}>
              <capsuleGeometry args={[0.028, 0.08, 4, 8]} />
              <meshStandardMaterial color="#6b9a75" roughness={0.8} />
            </mesh>
          </group>
          <mesh
            position={[0.45, 0.035, 0.06]}
            scale={[0.17, 0.08, 0.14]}
            castShadow
            raycast={NO_RAYCAST}
          >
            <dodecahedronGeometry args={[1, 0]} />
            <meshStandardMaterial color="#b9a07e" roughness={0.9} flatShading />
          </mesh>
        </group>
      );
    }
  }
}

function PineTree({
  x,
  z,
  scale,
  rotation,
}: {
  x: number;
  z: number;
  scale: number;
  rotation: number;
}) {
  return (
    <group position={[x, 0, z]} scale={scale} rotation={[0, rotation, 0]}>
      <mesh position={[0, 0.07, 0]} castShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[0.042, 0.055, 0.16, 7]} />
        <meshStandardMaterial color="#6e4b2f" roughness={0.9} />
      </mesh>
      <mesh position={[0, 0.22, 0]} castShadow raycast={NO_RAYCAST}>
        <coneGeometry args={[0.205, 0.27, 7]} />
        <meshStandardMaterial color="#23563f" roughness={0.82} flatShading />
      </mesh>
      <mesh position={[0, 0.36, 0]} castShadow raycast={NO_RAYCAST}>
        <coneGeometry args={[0.155, 0.23, 7]} />
        <meshStandardMaterial color="#2c684a" roughness={0.82} flatShading />
      </mesh>
      <mesh position={[0, 0.49, 0]} castShadow raycast={NO_RAYCAST}>
        <coneGeometry args={[0.1, 0.19, 7]} />
        <meshStandardMaterial color="#3a7b57" roughness={0.82} flatShading />
      </mesh>
    </group>
  );
}

function Sheep({
  x,
  z,
  scale,
  rotation,
}: {
  x: number;
  z: number;
  scale: number;
  rotation: number;
}) {
  const wool = "#f8f2e4";
  const dark = "#4e4136";
  return (
    <group position={[x, 0.1 * scale, z]} scale={scale} rotation={[0, rotation, 0]}>
      <mesh scale={[1.22, 0.92, 0.95]} castShadow raycast={NO_RAYCAST}>
        <icosahedronGeometry args={[0.125, 1]} />
        <meshStandardMaterial color={wool} roughness={0.95} flatShading />
      </mesh>
      {/* Fluffy tuft */}
      <mesh position={[-0.04, 0.09, 0.01]} scale={0.8} castShadow raycast={NO_RAYCAST}>
        <icosahedronGeometry args={[0.085, 1]} />
        <meshStandardMaterial color="#fffaf0" roughness={0.95} flatShading />
      </mesh>
      {/* Head */}
      <mesh position={[0.155, 0.035, 0]} scale={[0.8, 0.85, 0.72]} castShadow raycast={NO_RAYCAST}>
        <icosahedronGeometry args={[0.082, 1]} />
        <meshStandardMaterial color={dark} roughness={0.85} flatShading />
      </mesh>
      <mesh position={[0.215, 0.055, -0.045]} rotation={[0, 0, 1.1]} raycast={NO_RAYCAST}>
        <coneGeometry args={[0.028, 0.065, 5]} />
        <meshStandardMaterial color={dark} roughness={0.85} />
      </mesh>
      <mesh position={[0.215, 0.055, 0.045]} rotation={[0, 0, 1.1]} raycast={NO_RAYCAST}>
        <coneGeometry args={[0.028, 0.065, 5]} />
        <meshStandardMaterial color={dark} roughness={0.85} />
      </mesh>
      {/* Four tiny legs */}
      {[
        [-0.07, 0.045],
        [-0.07, -0.045],
        [0.065, 0.045],
        [0.065, -0.045],
      ].map(([lx, lz], i) => (
        <mesh key={i} position={[lx, -0.11, lz]} raycast={NO_RAYCAST}>
          <cylinderGeometry args={[0.018, 0.016, 0.09, 6]} />
          <meshStandardMaterial color={dark} roughness={0.85} />
        </mesh>
      ))}
    </group>
  );
}

function WheatCluster({
  x,
  z,
  rotation,
  scale,
}: {
  x: number;
  z: number;
  rotation: number;
  scale: number;
}) {
  const stalks: [number, number, number][] = [
    [0, 0, 0.23],
    [-0.045, 0.025, 0.2],
    [0.045, -0.02, 0.21],
  ];
  return (
    <group position={[x, 0, z]} rotation={[0, (rotation * Math.PI) / 180, 0]} scale={scale}>
      {stalks.map(([sx, sz, height], i) => (
        <group key={i} position={[sx, 0, sz]} rotation={[0, 0, i === 1 ? 0.1 : i === 2 ? -0.1 : 0]}>
          <mesh position={[0, height / 2, 0]} raycast={NO_RAYCAST}>
            <cylinderGeometry args={[0.011, 0.014, height, 5]} />
            <meshStandardMaterial color="#b88a34" roughness={0.85} />
          </mesh>
          <mesh position={[0, height + 0.035, 0]} scale={[0.85, 1.6, 0.85]} raycast={NO_RAYCAST}>
            <icosahedronGeometry args={[0.042, 0]} />
            <meshStandardMaterial
              color="#f8d77a"
              roughness={0.7}
              emissive="#c08b25"
              emissiveIntensity={0.12}
              flatShading
            />
          </mesh>
        </group>
      ))}
    </group>
  );
}

function ClayMound({
  x,
  z,
  scale,
  rotation,
  color,
}: {
  x: number;
  z: number;
  scale: number;
  rotation: number;
  color: string;
}) {
  return (
    <mesh
      position={[x, 0.055 * scale, z]}
      scale={[0.3 * scale, 0.215 * scale, 0.24 * scale]}
      rotation={[0, rotation, 0]}
      castShadow
      receiveShadow
      raycast={NO_RAYCAST}
    >
      <sphereGeometry args={[1, 9, 6]} />
      <meshStandardMaterial color={color} roughness={0.9} flatShading />
    </mesh>
  );
}

function MountainPeak({
  x,
  z,
  scale,
  rotation,
}: {
  x: number;
  z: number;
  scale: number;
  rotation: number;
}) {
  return (
    <group position={[x, 0, z]} scale={scale} rotation={[0, rotation, 0]}>
      <mesh position={[0, 0.25, 0]} castShadow receiveShadow raycast={NO_RAYCAST}>
        <coneGeometry args={[0.27, 0.5, 5]} />
        <meshStandardMaterial color="#74879a" roughness={0.85} flatShading />
      </mesh>
      <mesh position={[0, 0.405, 0]} castShadow raycast={NO_RAYCAST}>
        <coneGeometry args={[0.135, 0.19, 5]} />
        <meshStandardMaterial color="#f3f6f8" roughness={0.78} flatShading />
      </mesh>
    </group>
  );
}

function NumberToken({ number }: { number: number }) {
  const texture = useMemo(() => numberTokenTexture(number), [number]);
  if (number === 0) return null;
  return (
    <group>
      <mesh position={[0, 0.028, 0]} castShadow receiveShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[0.395, 0.41, 0.056, 40]} />
        <meshStandardMaterial color="#f8edd5" roughness={0.58} metalness={0.02} />
      </mesh>
      <mesh position={[0, 0.02, 0]} rotation={[Math.PI / 2, 0, 0]} raycast={NO_RAYCAST}>
        <torusGeometry args={[0.4, 0.019, 8, 48]} />
        <meshStandardMaterial color="#b98a4d" roughness={0.5} metalness={0.15} />
      </mesh>
      <mesh position={[0, 0.06, 0]} rotation={[-Math.PI / 2, 0, 0]} raycast={NO_RAYCAST}>
        <planeGeometry args={[0.66, 0.66]} />
        <meshBasicMaterial map={texture} transparent toneMapped={false} depthWrite={false} />
      </mesh>
    </group>
  );
}

interface HexTileProps {
  hex: Hex;
  onHexClick?: (event: ThreeEvent<MouseEvent>, hexId: number) => void;
  onHexHover?: (hexId: number | null) => void;
  interactive?: boolean;
}

/**
 * One layered island tile: earth base, sandy rim, painted terrain top, a
 * ceramic number token and miniature terrain. All decorative meshes opt out
 * of raycasting; separate hit proxies handle clicks.
 */
export function HexTile({ hex, onHexClick, onHexHover, interactive = false }: HexTileProps) {
  const meta = TERRAIN_META[hex.terrain] ?? TERRAIN_META.desert;
  const handlers = interactive
    ? {
        onClick: (event: ThreeEvent<MouseEvent>) => onHexClick?.(event, hex.id),
        onPointerOver: () => onHexHover?.(hex.id),
        onPointerOut: () => onHexHover?.(null),
      }
    : {};
  return (
    <group position={[hex.x, 0, hex.z]}>
      {/* Earth base */}
      <mesh position={[0, 0.09, 0]} castShadow receiveShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[0.985, 1.0, 0.18, 6]} />
        <meshStandardMaterial color="#7f5738" roughness={0.86} flatShading />
      </mesh>
      {/* Sandy rim */}
      <mesh position={[0, 0.21, 0]} castShadow receiveShadow raycast={NO_RAYCAST}>
        <cylinderGeometry args={[0.975, 0.985, 0.06, 6]} />
        <meshStandardMaterial color="#d8b781" roughness={0.9} flatShading />
      </mesh>
      {/* Terrain top slab */}
      <mesh position={[0, 0.285, 0]} castShadow receiveShadow raycast={NO_RAYCAST} {...handlers}>
        <cylinderGeometry args={[0.932, 0.948, 0.09, 6]} />
        <meshStandardMaterial color={meta.top} roughness={0.86} flatShading />
      </mesh>
      {/* Subtle border inlay on the top slab */}
      <mesh position={[0, 0.332, 0]} rotation={[-Math.PI / 2, 0, 0]} raycast={NO_RAYCAST}>
        <torusGeometry args={[0.76, 0.012, 6, 48]} />
        <meshStandardMaterial color={meta.edge} roughness={0.9} transparent opacity={0.55} />
      </mesh>
      <group position={[0, TOP_Y, 0]}>
        <TerrainProps hex={hex} />
        <NumberToken number={hex.number} />
      </group>
    </group>
  );
}
