import type { CSSProperties } from "react";
import { cn } from "@/lib/cn";
import { PLAYER_COLOR_META } from "@/lib/theme";
import type { PlayerColor } from "@/protocol/game.gen";

interface EmblemProps {
  color: PlayerColor;
  size?: "xs" | "sm" | "md" | "lg";
  className?: string;
  muted?: boolean;
}

const sizes = {
  xs: "h-5 w-5",
  sm: "h-7 w-7",
  md: "h-9 w-9",
  lg: "h-12 w-12",
};

function EmblemGlyph({ emblem }: { emblem: "flame" | "wave" | "wheat" | "star" }) {
  switch (emblem) {
    case "flame":
      return (
        <path
          d="M12 3.2c.7 3-2.9 4.6-2.9 8.2 0 1.2.5 2.2 1.3 3.1-.5-2.3.5-4.2 2.1-5.9.2 1.5 1 2.1 2 3.2.9.9 1.5 1.9 1.5 3.3a5.9 5.9 0 0 1-11.8 0c0-4 3.3-6.2 4.3-9.2.8 1.7.9 3.1.6 5 .4-2.7 1.3-4.6 2.9-7.7Z"
          fill="currentColor"
        />
      );
    case "wave":
      return (
        <path
          d="M3 9.6c2.6 0 2.6-2.2 5.2-2.2s2.6 2.2 5.2 2.2S16 7.4 18.6 7.4 21 8.6 21 9.6M3 14.3c2.6 0 2.6-2.2 5.2-2.2s2.6 2.2 5.2 2.2 2.5-2.2 5.1-2.2S21 13.3 21 14.3M3 19c2.6 0 2.6-2.2 5.2-2.2s2.6 2.2 5.2 2.2 2.5-2.2 5.1-2.2S21 18 21 19"
          fill="none"
          stroke="currentColor"
          strokeWidth="2.4"
          strokeLinecap="round"
        />
      );
    case "wheat":
      return (
        <g fill="currentColor">
          <path d="M12 21V7" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
          <ellipse cx="8.6" cy="9.2" rx="2.2" ry="1.5" transform="rotate(-38 8.6 9.2)" />
          <ellipse cx="15.4" cy="9.2" rx="2.2" ry="1.5" transform="rotate(38 15.4 9.2)" />
          <ellipse cx="8.6" cy="13.8" rx="2.2" ry="1.5" transform="rotate(-38 8.6 13.8)" />
          <ellipse cx="15.4" cy="13.8" rx="2.2" ry="1.5" transform="rotate(38 15.4 13.8)" />
          <ellipse cx="12" cy="5.3" rx="1.8" ry="2.6" />
          <ellipse cx="12" cy="10.5" rx="1.6" ry="2.2" fillOpacity=".85" />
        </g>
      );
    case "star":
      return (
        <path
          d="m12 3.2 2.5 5.4 5.9.7-4.4 4 1.2 5.9L12 16.3l-5.2 2.9L8 13.3l-4.4-4 5.9-.7L12 3.2Z"
          fill="currentColor"
        />
      );
  }
}

/** Player emblem = seat color + unique shape, so ownership never relies on color alone. */
export function PlayerEmblem({ color, size = "md", className, muted = false }: EmblemProps) {
  const meta = PLAYER_COLOR_META[color] ?? PLAYER_COLOR_META.crimson;
  const style = {
    background: `radial-gradient(circle at 32% 26%, ${meta.light} 0%, ${meta.hex} 46%, ${meta.dark} 100%)`,
    color: meta.ink,
    boxShadow: `inset 0 1px 0 rgb(255 255 255 / .45), inset 0 -2px 3px rgb(0 0 0 / .28), 0 6px 12px -6px ${meta.hex}99`,
  } as CSSProperties;
  return (
    <span
      className={cn(
        "inline-flex shrink-0 items-center justify-center rounded-full border border-white/30",
        sizes[size],
        muted && "opacity-55 saturate-50",
        className,
      )}
      style={style}
      title={meta.label}
    >
      <svg viewBox="0 0 24 24" className="h-[62%] w-[62%]" aria-hidden="true">
        <EmblemGlyph emblem={meta.emblem} />
      </svg>
    </span>
  );
}
