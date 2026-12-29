import { RoundedBox } from "@react-three/drei";
import { useMemo } from "react";
import type { Board, HarborType } from "@/protocol/board.gen";
import { harborTexture } from "./textures";
import { NO_RAYCAST } from "./util";

/**
 * A harbor dock is built directly onto one coastal edge:
 *  - its wide shore platform spans almost corner-to-corner along the edge,
 *  - the jetty runs perpendicular to the edge on the edge's true outward normal,
 *  - a compact sign on two slim posts marks the trade rate at the seaward end.
 *
 * The group is centred on the edge midpoint and rotated so local +X is the
 * outward normal and local Z runs along the coast from corner to corner.
 */
export function Harbors({ board }: { board: Board }) {
  const harbors = useMemo(
    () =>
      board.edges
        .filter((edge) => edge.harbor)
        .map((edge) => {
          const a = board.vertices[edge.a];
          const b = board.vertices[edge.b];
          const mx = (a.x + b.x) / 2;
          const mz = (a.z + b.z) / 2;

          // Perpendicular to the coastal edge, pointing away from the tile.
          const ex = b.x - a.x;
          const ez = b.z - a.z;
          const edgeLen = Math.hypot(ex, ez) || 1;
          let nx = ez / edgeLen;
          let nz = -ex / edgeLen;
          const hex = board.hexes[edge.hexes[0]];
          const awayX = hex ? mx - hex.x : mx;
          const awayZ = hex ? mz - hex.z : mz;
          if (nx * awayX + nz * awayZ < 0) {
            nx = -nx;
            nz = -nz;
          }
          return {
            id: edge.id,
            harbor: (edge.harbor ?? "3:1") as HarborType,
            mx,
            mz,
            angle: -Math.atan2(nz, nx),
            signX: mx + nx * 1.26,
            signZ: mz + nz * 1.26,
          };
        }),
    [board],
  );

  return (
    <group>
      {harbors.map((h) => (
        <HarborPier key={h.id} {...h} />
      ))}
    </group>
  );
}

interface HarborPierProps {
  harbor: HarborType;
  mx: number;
  mz: number;
  angle: number;
  signX: number;
  signZ: number;
}

function HarborPier({ harbor, mx, mz, angle, signX, signZ }: HarborPierProps) {
  const texture = useMemo(() => harborTexture(harbor), [harbor]);
  const wood = "#96643f";
  const lightWood = "#b37d4c";
  const darkWood = "#5a3922";
  const plankSeams = [0.1, 0.38, 0.66, 0.94, 1.22];
  const pilings = [
    { x: 0.52, z: -0.13 },
    { x: 0.52, z: 0.13 },
    { x: 0.98, z: -0.13 },
    { x: 0.98, z: 0.13 },
    { x: 1.36, z: -0.13 },
    { x: 1.36, z: 0.13 },
  ];

  return (
    <group>
      <group position={[mx, -0.045, mz]} rotation={[0, angle, 0]}>
        {/* Shore platform: nearly corner-to-corner (0.94 wide between the two
            tile corners), overlapping the coast so its alignment is obvious. */}
        <RoundedBox
          args={[0.66, 0.07, 0.94]}
          radius={0.035}
          smoothness={3}
          position={[0.07, 0.03, 0]}
          castShadow
          receiveShadow
          raycast={NO_RAYCAST}
        >
          <meshStandardMaterial color={lightWood} roughness={0.8} />
        </RoundedBox>
        {[-0.22, 0.0, 0.22].map((z) => (
          <mesh key={z} position={[0.07, 0.068, z]} raycast={NO_RAYCAST}>
            <boxGeometry args={[0.58, 0.008, 0.018]} />
            <meshStandardMaterial color={darkWood} roughness={0.9} transparent opacity={0.45} />
          </mesh>
        ))}
        {/* Low brass cleats near the two shore corners — small cues that tie
            the platform to the tile's corner vertices without blocking pieces. */}
        {[-0.4, 0.4].map((z) => (
          <group key={z} position={[-0.16, 0.085, z]}>
            <mesh castShadow raycast={NO_RAYCAST}>
              <cylinderGeometry args={[0.05, 0.06, 0.055, 10]} />
              <meshStandardMaterial color="#e3a83f" roughness={0.4} metalness={0.35} />
            </mesh>
            <mesh position={[0, 0.04, 0]} raycast={NO_RAYCAST}>
              <sphereGeometry args={[0.032, 10, 8]} />
              <meshStandardMaterial color="#f7cf78" roughness={0.35} metalness={0.35} />
            </mesh>
          </group>
        ))}

        {/* Main jetty running straight out from the middle of the edge. */}
        <RoundedBox
          args={[1.26, 0.07, 0.36]}
          radius={0.03}
          smoothness={3}
          position={[0.86, 0.025, 0]}
          castShadow
          receiveShadow
          raycast={NO_RAYCAST}
        >
          <meshStandardMaterial color={wood} roughness={0.82} />
        </RoundedBox>
        {plankSeams.map((x) => (
          <mesh key={x} position={[x, 0.063, 0]} raycast={NO_RAYCAST}>
            <boxGeometry args={[0.016, 0.008, 0.32]} />
            <meshStandardMaterial color={darkWood} roughness={0.9} transparent opacity={0.5} />
          </mesh>
        ))}

        {/* Pilings going down into the sea */}
        {pilings.map((post, i) => (
          <mesh key={i} position={[post.x, -0.25, post.z]} castShadow raycast={NO_RAYCAST}>
            <cylinderGeometry args={[0.038, 0.046, 0.5, 8]} />
            <meshStandardMaterial color={darkWood} roughness={0.9} />
          </mesh>
        ))}

        {/* Compact rate sign at the seaward end on two slim posts. The sign
            sits below a slim top bar, so nothing crosses the lettering. */}
        {[-0.54, 0.54].map((z) => (
          <mesh key={z} position={[1.26, 0.28, z]} castShadow raycast={NO_RAYCAST}>
            <cylinderGeometry args={[0.036, 0.048, 1.2, 8]} />
            <meshStandardMaterial color={darkWood} roughness={0.86} />
          </mesh>
        ))}
        <RoundedBox
          args={[0.085, 0.075, 1.18]}
          radius={0.028}
          smoothness={2}
          position={[1.26, 0.89, 0]}
          castShadow
          raycast={NO_RAYCAST}
        >
          <meshStandardMaterial color={darkWood} roughness={0.84} />
        </RoundedBox>
        {[-0.54, 0.54].map((z) => (
          <mesh key={z} position={[1.26, 0.955, z]} castShadow raycast={NO_RAYCAST}>
            <sphereGeometry args={[0.058, 12, 10]} />
            <meshStandardMaterial color="#f2b441" roughness={0.38} metalness={0.3} />
          </mesh>
        ))}
      </group>

      {/* Billboard sign face, sized to hang between the posts and below the bar. */}
      <sprite position={[signX, 0.55, signZ]} scale={[1.02, 0.51, 1]} renderOrder={2}>
        <spriteMaterial map={texture} transparent depthWrite={false} toneMapped={false} />
      </sprite>
    </group>
  );
}
