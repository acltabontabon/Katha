import { SlidersHorizontal } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

type Props = {
  /** Optional wrapper classes from the parent (e.g. alignment tweaks). */
  className?: string;
  onOpenSetup: () => void;
  onCopy: () => void;
  onToggleRaw: () => void;
  rawOpen: boolean;
  onToggleFocus: () => void;
  focusMode: boolean;
};

const menuPanelClass =
  "absolute right-0 top-full z-[110] mt-1 w-max min-w-[10.25rem] max-w-[min(18rem,calc(100vw-2rem))] rounded-xl border border-parchment-200/40 bg-parchment-50/95 py-1 pl-0.5 pr-0.5 shadow-[0_4px_20px_-14px_rgba(31,26,20,.1)]";

const menuItemClass =
  "flex w-full items-center rounded-md px-2.5 py-1.5 text-left font-sans text-[13px] leading-snug text-ink-600/95 transition-colors hover:bg-parchment-200/35 hover:text-ink-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-stone-300/60";

export function ChapterJournalActions({
  className = "",
  onOpenSetup,
  onCopy,
  onToggleRaw,
  rawOpen,
  onToggleFocus,
  focusMode,
}: Props) {
  const [open, setOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: MouseEvent | TouchEvent) => {
      const el = wrapRef.current;
      if (!el || el.contains(e.target as Node)) return;
      setOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("touchstart", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("touchstart", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const close = () => setOpen(false);

  const triggerClass =
    "inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full border-0 bg-transparent text-stone-400 shadow-none transition-colors duration-150 hover:bg-stone-200/35 hover:text-stone-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-stone-300/80 focus-visible:ring-offset-0";

  return (
    <div className={className.trim()}>
      <div ref={wrapRef} className="relative inline-block">
        <button
          type="button"
          className={`${triggerClass} ${open ? "bg-stone-200/35 text-stone-700" : ""}`}
          aria-label="Chapter actions"
          aria-haspopup="menu"
          aria-expanded={open}
          onClick={() => setOpen((v) => !v)}
        >
          <SlidersHorizontal className="h-4 w-4" strokeWidth={1.65} aria-hidden />
        </button>

        {open ? (
          <div role="menu" aria-orientation="vertical" className={menuPanelClass}>
            <button
              type="button"
              role="menuitem"
              className={`${menuItemClass} mx-0.5 mt-0.5`}
              onClick={() => {
                void onCopy();
                close();
              }}
            >
              Copy chapter
            </button>
            <button
              type="button"
              role="menuitem"
              className={`${menuItemClass} mx-0.5`}
              onClick={() => {
                onToggleRaw();
                close();
              }}
            >
              {rawOpen ? "Hide source material" : "View source material"}
            </button>
            <button
              type="button"
              role="menuitem"
              className={`${menuItemClass} mx-0.5`}
              onClick={() => {
                onToggleFocus();
                close();
              }}
            >
              {focusMode ? "Exit focus mode" : "Focus mode"}
            </button>

            <div className="my-1 px-1.5" role="separator" aria-hidden>
              <KathaArchiveDivider variant="compact" />
            </div>

            <button
              type="button"
              role="menuitem"
              className={`${menuItemClass} mx-0.5 mb-0.5`}
              onClick={() => {
                onOpenSetup();
                close();
              }}
            >
              Manage connection
            </button>
          </div>
        ) : null}
      </div>
    </div>
  );
}
