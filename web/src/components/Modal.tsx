import { Dialog } from "@base-ui/react/dialog";
import { X } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

interface ModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: ReactNode;
  description?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  dismissible?: boolean;
  className?: string;
  /** Visual tone: paper for form-like panels, dark for HUD overlays. */
  tone?: "paper" | "dark";
  /** Maximum panel width; content scrolls inside on smaller screens. */
  size?: "sm" | "md" | "lg";
}

const MODAL_WIDTHS = {
  sm: "min(calc(100vw - 2rem), 27rem)",
  md: "min(calc(100vw - 2rem), 33rem)",
  lg: "min(calc(100vw - 2rem), 46rem)",
} as const;

/**
 * Accessible modal built on Base UI Dialog: focus trap, escape handling and
 * scroll locking come for free. Non-dismissible modals ignore outside clicks
 * and Escape so required game choices cannot be skipped accidentally.
 */
export function Modal({
  open,
  onOpenChange,
  title,
  description,
  children,
  footer,
  dismissible = true,
  className,
  tone = "paper",
  size = "md",
}: ModalProps) {
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next && !dismissible) return;
        onOpenChange(next);
      }}
    >
      <Dialog.Portal>
        <Dialog.Backdrop className="modal-backdrop" />
        <Dialog.Popup
          className={cn(
            "modal-panel rounded-[1.75rem] p-5 sm:p-7",
            tone === "paper" ? "panel-paper" : "panel text-cream",
            className,
          )}
          style={{ width: MODAL_WIDTHS[size] }}
        >
          <div className="flex items-start justify-between gap-4">
            <div className="min-w-0">
              <Dialog.Title
                className={cn(
                  "text-balance text-xl font-extrabold tracking-[-0.02em] sm:text-2xl",
                  tone === "paper" ? "text-ink" : "text-cream",
                )}
              >
                {title}
              </Dialog.Title>
              {description && (
                <Dialog.Description
                  className={cn(
                    "mt-1.5 text-sm font-medium leading-relaxed",
                    tone === "paper" ? "text-ink-soft" : "text-parchment/75",
                  )}
                >
                  {description}
                </Dialog.Description>
              )}
            </div>
            {dismissible && (
              <Dialog.Close
                aria-label="Close"
                className={cn(
                  "grid h-9 w-9 shrink-0 place-items-center rounded-full transition",
                  tone === "paper"
                    ? "bg-ink/5 text-ink-soft hover:bg-ink/10 hover:text-ink"
                    : "bg-white/8 text-parchment/80 hover:bg-white/15 hover:text-cream",
                )}
              >
                <X className="h-4 w-4" />
              </Dialog.Close>
            )}
          </div>
          <div className="mt-5">{children}</div>
          {footer && (
            <div className="mt-6 flex flex-wrap items-center justify-end gap-2.5">{footer}</div>
          )}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
