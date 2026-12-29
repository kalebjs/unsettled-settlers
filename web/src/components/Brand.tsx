import { cn } from "@/lib/cn";

export function BrandMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 64 64" className={cn("h-10 w-10", className)} aria-hidden="true">
      <defs>
        <linearGradient id="bm-gold" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#ffe08a" />
          <stop offset="0.55" stopColor="#f2b441" />
          <stop offset="1" stopColor="#d08e24" />
        </linearGradient>
        <linearGradient id="bm-sea" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#2e8a86" />
          <stop offset="1" stopColor="#0b2f34" />
        </linearGradient>
      </defs>
      <path d="M32 3.5 56.3 17.7v28.6L32 60.5 7.7 46.3V17.7L32 3.5Z" fill="url(#bm-gold)" />
      <path d="M32 8.7 51.7 20v24L32 55.3 12.3 44V20L32 8.7Z" fill="url(#bm-sea)" />
      <circle cx="43" cy="20.5" r="4.6" fill="#ffd36f" />
      <path
        d="M15 42.5c3.8-3 7.2-3 10.8 0 3.4 2.8 6.8 2.8 10.2 0 3.6-3 7-3 10.9 0l2.2 1.8v6.4L32 59.2 10.9 50.7v-6.4l4.1-1.8Z"
        fill="#f7ead0"
      />
      <path
        d="M14.5 37.8c3.8-3 7.2-3 10.8 0 3.5 2.8 6.9 2.8 10.3 0 3.5-2.9 7-2.9 10.8 0"
        fill="none"
        stroke="#9bd8d0"
        strokeWidth="2.5"
        strokeLinecap="round"
      />
      <path d="M25.3 42.3 32 31.5l6.7 10.8H25.3Z" fill="#f2b441" />
      <path d="M29 42.3h6v6.9h-6z" fill="#e86a4a" />
      <path d="M32 27.5v4" stroke="#fff8ea" strokeWidth="2" strokeLinecap="round" />
    </svg>
  );
}

export function Brand({ compact = false, className }: { compact?: boolean; className?: string }) {
  return (
    <span className={cn("inline-flex items-center gap-2.5", className)}>
      <BrandMark
        className={compact ? "h-8 w-8" : "h-11 w-11 drop-shadow-[0_6px_10px_rgba(0,0,0,0.35)]"}
      />
      <span className="flex flex-col leading-none">
        <span
          className={cn(
            "font-extrabold tracking-[-0.035em] text-cream",
            compact ? "text-[1.05rem]" : "text-[1.35rem]",
          )}
        >
          Unsettled
        </span>
        <span
          className={cn(
            "font-extrabold uppercase tracking-[0.22em] text-gold",
            compact ? "text-[0.52rem]" : "text-[0.6rem]",
          )}
        >
          Settlers
        </span>
      </span>
    </span>
  );
}
