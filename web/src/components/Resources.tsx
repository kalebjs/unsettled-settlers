import type { CSSProperties } from "react";
import { cn } from "@/lib/cn";
import { RESOURCE_META, RESOURCES } from "@/lib/theme";
import type { Resource, ResourceCounts } from "@/protocol/game.gen";

interface IconProps {
  resource: Resource;
  className?: string;
  style?: CSSProperties;
}

/** Original, hand-drawn resource marks used across cards, costs and harbors. */
export function ResourceIcon({ resource, className, style }: IconProps) {
  const common = {
    className: cn("h-6 w-6", className),
    style,
    viewBox: "0 0 32 32",
    fill: "none" as const,
  };
  switch (resource) {
    case "brick":
      return (
        <svg {...common} aria-hidden="true">
          <rect x="4" y="18" width="11" height="7" rx="2" fill="currentColor" />
          <rect x="17" y="18" width="11" height="7" rx="2" fill="currentColor" />
          <rect x="10" y="10" width="12" height="7" rx="2" fill="currentColor" />
          <path
            d="M7 21.5h5M20 21.5h5M13 13.5h6"
            stroke="white"
            strokeOpacity=".32"
            strokeWidth="1.4"
            strokeLinecap="round"
          />
        </svg>
      );
    case "lumber":
      return (
        <svg {...common} aria-hidden="true">
          <rect x="14.6" y="22" width="2.8" height="6" rx="1.2" fill="currentColor" />
          <path d="M16 4.5 24.5 15h-3.2l4.2 5.8H6.5L10.7 15H7.5L16 4.5Z" fill="currentColor" />
          <path
            d="M16 9.5V20"
            stroke="white"
            strokeOpacity=".28"
            strokeWidth="1.4"
            strokeLinecap="round"
          />
        </svg>
      );
    case "wool":
      return (
        <svg {...common} aria-hidden="true">
          <circle cx="11" cy="16" r="5" fill="currentColor" />
          <circle cx="16.5" cy="12.5" r="4.6" fill="currentColor" />
          <circle cx="21" cy="16.5" r="5" fill="currentColor" />
          <circle cx="15.5" cy="20" r="4.3" fill="currentColor" />
          <circle cx="24.2" cy="12.5" r="3.6" fill="currentColor" />
          <path
            d="M24.5 12.2c1.8 0 3 1 3.4 2.3"
            stroke="currentColor"
            strokeWidth="3"
            strokeLinecap="round"
          />
          <circle cx="26.8" cy="13.5" r="0.9" fill="#17302f" fillOpacity=".65" />
          <path
            d="M10.5 15c.8-1.4 2-2 3-2.2M17 21.5c1.2-.2 2.3-.8 3-1.7"
            stroke="white"
            strokeOpacity=".3"
            strokeWidth="1.3"
            strokeLinecap="round"
          />
        </svg>
      );
    case "grain":
      return (
        <svg {...common} aria-hidden="true">
          <path d="M16 28V8" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
          <ellipse
            cx="11.2"
            cy="12"
            rx="3.2"
            ry="2.2"
            transform="rotate(-38 11.2 12)"
            fill="currentColor"
          />
          <ellipse
            cx="20.8"
            cy="12"
            rx="3.2"
            ry="2.2"
            transform="rotate(38 20.8 12)"
            fill="currentColor"
          />
          <ellipse
            cx="11.2"
            cy="18"
            rx="3.2"
            ry="2.2"
            transform="rotate(-38 11.2 18)"
            fill="currentColor"
          />
          <ellipse
            cx="20.8"
            cy="18"
            rx="3.2"
            ry="2.2"
            transform="rotate(38 20.8 18)"
            fill="currentColor"
          />
          <ellipse cx="16" cy="7" rx="2.4" ry="3.5" fill="currentColor" />
          <ellipse cx="16" cy="15" rx="2.2" ry="3" fill="currentColor" fillOpacity=".82" />
          <path
            d="M13 24.5c2-1.4 4-1.4 6 0"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
          />
        </svg>
      );
    case "ore":
      return (
        <svg {...common} aria-hidden="true">
          <path d="M16 4.5 26.5 12l-3.8 14.5H9.3L5.5 12 16 4.5Z" fill="currentColor" />
          <path d="M16 4.5 12.3 12l3.7 14.5L19.7 12 16 4.5Z" fill="white" fillOpacity=".2" />
          <path
            d="M5.5 12h20.9M12.3 12 9.3 26.5M19.7 12l3 14.5M16 4.5V26.5"
            stroke="white"
            strokeOpacity=".3"
            strokeWidth="1.1"
            strokeLinejoin="round"
          />
        </svg>
      );
    default:
      return null;
  }
}

const cardSizes = {
  xs: "h-[4.6rem] w-[3.7rem] rounded-xl p-1.5",
  sm: "h-[5.6rem] w-[4.4rem] rounded-xl p-2",
  md: "h-[7.2rem] w-[5.6rem] rounded-2xl p-2.5",
  lg: "h-[8.8rem] w-[6.8rem] rounded-[1.35rem] p-3",
};

interface ResourceCardProps {
  resource: Resource;
  count?: number;
  size?: keyof typeof cardSizes;
  selected?: boolean;
  dimmed?: boolean;
  disabled?: boolean;
  onClick?: () => void;
  className?: string;
  label?: string;
}

/**
 * ResourceCard is a tactile, illustrated card used in the hand, pickers and
 * trade builder. It can be a button when onClick is supplied.
 */
export function ResourceCard({
  resource,
  count,
  size = "md",
  selected = false,
  dimmed = false,
  disabled = false,
  onClick,
  className,
  label,
}: ResourceCardProps) {
  const meta = RESOURCE_META[resource];
  const style = {
    "--rc": meta.color,
    "--rc-dark": meta.dark,
    "--rc-light": meta.light,
    "--rc-soft": meta.soft,
  } as CSSProperties;

  const compact = size === "xs";
  const classes = cn(
    "resource-card group relative flex select-none flex-col justify-between overflow-hidden border text-left",
    cardSizes[size],
    selected && "is-selected",
    (onClick || disabled) &&
      "transition-transform duration-150 hover:-translate-y-0.5 active:translate-y-0",
    disabled && "cursor-not-allowed opacity-45 saturate-50 hover:translate-y-0",
    className,
  );

  const decoration = (
    <>
      <span className="pointer-events-none absolute -right-6 -top-7 h-16 w-16 rounded-full bg-white/20 blur-[1px]" />
      <span className="pointer-events-none absolute inset-x-0 bottom-0 h-1/2 bg-gradient-to-t from-black/25 to-transparent" />
      <span
        className={cn(
          "pointer-events-none absolute inset-0 z-[1] bg-[#071b1e]/60 transition-opacity",
          dimmed ? "opacity-100" : "opacity-0",
        )}
      />
    </>
  );

  const inner = compact ? (
    <>
      {decoration}
      <span className="relative z-0 text-left text-[0.48rem] font-extrabold uppercase tracking-[0.06em] text-white/90 drop-shadow-sm">
        {label ?? meta.label}
      </span>
      <span className="relative z-0 mx-auto flex h-7 w-7 items-center justify-center rounded-full bg-white/18 ring-1 ring-white/30">
        <ResourceIcon
          resource={resource}
          className="h-5 w-5 text-white drop-shadow-[0_2px_2px_rgba(0,0,0,0.25)]"
        />
      </span>
      {count !== undefined && (
        <span
          className="absolute bottom-1 left-1/2 z-[2] grid h-5 min-w-7 -translate-x-1/2 place-items-center rounded-full bg-cream px-1.5 text-[0.8rem] font-black leading-none text-ink shadow-[0_2px_4px_rgba(0,0,0,0.4)] ring-1 ring-ink/15"
          aria-hidden="true"
        >
          {count}
        </span>
      )}
    </>
  ) : (
    <>
      {decoration}
      <span className="relative z-0 flex items-center justify-between gap-1">
        <span className="text-[0.58rem] font-extrabold uppercase tracking-[0.12em] text-white/90 drop-shadow-sm">
          {label ?? meta.label}
        </span>
        <span className="rounded-full bg-black/15 px-1.5 py-0.5 text-[0.55rem] font-extrabold uppercase tracking-wider text-white/85">
          {meta.glyph}
        </span>
      </span>
      <span className="relative z-0 mx-auto flex items-center justify-center">
        <span className="flex h-10 w-10 items-center justify-center rounded-full bg-white/18 ring-1 ring-white/30 backdrop-blur-[2px] sm:h-11 sm:w-11">
          <ResourceIcon
            resource={resource}
            className="h-7 w-7 text-white drop-shadow-[0_2px_2px_rgba(0,0,0,0.25)]"
          />
        </span>
      </span>
      <span className="relative z-[2] flex items-end justify-between">
        {count !== undefined ? (
          <span className="flex items-baseline gap-0.5 text-white drop-shadow-[0_2px_2px_rgba(0,0,0,0.3)]">
            <span
              className={cn(
                "font-extrabold leading-none tracking-tight",
                size === "lg" ? "text-3xl" : size === "md" ? "text-2xl" : "text-xl",
              )}
            >
              {count}
            </span>
            <span className="text-[0.6rem] font-bold uppercase tracking-wider text-white/75">
              {count === 1 ? "card" : "cards"}
            </span>
          </span>
        ) : (
          <span className="text-[0.62rem] font-extrabold uppercase tracking-widest text-white/80">
            {meta.glyph}
          </span>
        )}
        <span className="h-1.5 w-6 rounded-full bg-white/35" />
      </span>
    </>
  );

  if (onClick) {
    return (
      <button
        type="button"
        style={style}
        className={classes}
        onClick={onClick}
        disabled={disabled}
        aria-pressed={selected}
        aria-label={`${meta.label}${count !== undefined ? `, ${count} in hand` : ""}`}
      >
        {inner}
      </button>
    );
  }

  return (
    <div style={style} className={classes}>
      {inner}
    </div>
  );
}

interface ResourcePipsProps {
  counts: ResourceCounts | null | undefined;
  className?: string;
  size?: "sm" | "md";
  showZero?: boolean;
}

/** Compact cost / production chips, e.g. [brick 1] [lumber 1]. */
export function ResourcePips({
  counts,
  className,
  size = "sm",
  showZero = false,
}: ResourcePipsProps) {
  if (!counts) return null;
  const iconSize = size === "sm" ? "h-3.5 w-3.5" : "h-4 w-4";
  const textSize = size === "sm" ? "text-[0.68rem]" : "text-xs";
  return (
    <span className={cn("inline-flex flex-wrap items-center gap-1", className)}>
      {RESOURCES.map((resource) => {
        const count = counts[resource];
        if (count === 0 && !showZero) return null;
        const meta = RESOURCE_META[resource];
        return (
          <span
            key={resource}
            className={cn(
              "inline-flex items-center gap-1 rounded-full border px-1.5 py-0.5 font-extrabold",
              textSize,
              count === 0 && "opacity-35",
            )}
            style={{
              borderColor: `${meta.color}55`,
              backgroundColor: `${meta.color}1f`,
              color: meta.light,
            }}
            title={`${count} ${meta.label}`}
          >
            <ResourceIcon resource={resource} className={iconSize} />
            {count}
          </span>
        );
      })}
    </span>
  );
}
