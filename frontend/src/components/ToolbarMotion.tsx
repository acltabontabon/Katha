import { motion } from "framer-motion";
import { Copy, FileDown, Focus, MoreHorizontal, RefreshCw, ScrollText, Sparkles, Wrench } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { RangePreset } from "../types";
import { TimeRangeTabs } from "./TimeRangeTabs";

type Props = {
  preset: RangePreset;
  onPresetChange: (value: RangePreset) => void;
  customFrom: string;
  customTo: string;
  onCustomFromChange: (value: string) => void;
  onCustomToChange: (value: string) => void;
  loading: boolean;
  onGenerate: () => void;
  onRegenerate: () => void;
  onCopy: () => void;
  onExportMarkdown: () => void;
  onToggleRaw: () => void;
  rawOpen: boolean;
  hasActiveChapter: boolean;
  /** When false, hide the primary Generate button (empty state owns the CTA). */
  showTopPrimaryGenerate: boolean;
  focusMode: boolean;
  onToggleFocusMode: () => void;
  onOpenSetup: () => void;
  /** When false, show "Local AI setup" in the overflow menu. */
  localAIReady: boolean;
};

export function Toolbar(props: Props) {
  const {
    preset,
    onPresetChange,
    customFrom,
    customTo,
    onCustomFromChange,
    onCustomToChange,
    loading,
    onGenerate,
    onRegenerate,
    onCopy,
    onExportMarkdown,
    onToggleRaw,
    rawOpen,
    hasActiveChapter,
    showTopPrimaryGenerate,
    focusMode,
    onToggleFocusMode,
    onOpenSetup,
    localAIReady,
  } = props;

  const [menuOpen, setMenuOpen] = useState(false);
  const menuWrapRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!menuOpen) return;
    const onDoc = (e: MouseEvent) => {
      if (menuWrapRef.current && !menuWrapRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", onDoc);
    return () => document.removeEventListener("mousedown", onDoc);
  }, [menuOpen]);

  const closeMenu = () => setMenuOpen(false);

  const menuButtonClass =
    "flex w-full items-center gap-2 rounded-lg px-3 py-2.5 text-left text-sm text-ink-600 transition-colors hover:bg-parchment-100/90";

  return (
    <motion.div
      initial={{ opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.28 }}
      className="mb-6 border-b border-parchment-200/70 pb-6"
    >
      <div className="flex flex-col gap-4 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
        <div
          className={
            !showTopPrimaryGenerate && !loading
              ? "opacity-[0.88] transition-opacity"
              : "transition-opacity"
          }
        >
          <TimeRangeTabs
            preset={preset}
            onPresetChange={onPresetChange}
            customFrom={customFrom}
            customTo={customTo}
            onCustomFromChange={onCustomFromChange}
            onCustomToChange={onCustomToChange}
          />
        </div>
        <div
          className={`flex flex-wrap items-center gap-2 ${
            !showTopPrimaryGenerate && !loading ? "opacity-90 sm:opacity-95" : ""
          }`}
        >
          {showTopPrimaryGenerate ? (
            <motion.button
              type="button"
              whileHover={{ scale: 1.01 }}
              whileTap={{ scale: 0.99 }}
              onClick={onGenerate}
              disabled={loading}
              className="inline-flex items-center gap-2 rounded-xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm transition-opacity disabled:opacity-55"
            >
              <Sparkles className="h-4 w-4 shrink-0" strokeWidth={2} />
              {loading ? "Writing…" : "Generate Katha"}
            </motion.button>
          ) : null}

          <motion.button
            type="button"
            whileHover={{ scale: 1.03 }}
            whileTap={{ scale: 0.97 }}
            onClick={onToggleFocusMode}
            title={focusMode ? "Exit focus mode" : "Focus mode"}
            aria-label={focusMode ? "Exit focus mode" : "Focus mode"}
            className={`inline-flex h-10 w-10 items-center justify-center rounded-xl transition-colors ${
              focusMode
                ? "bg-parchment-200/80 text-accent-700"
                : "text-ink-500 hover:bg-parchment-100/80 hover:text-ink-700"
            }`}
          >
            <Focus className="h-4 w-4" strokeWidth={2} />
          </motion.button>

          <div ref={menuWrapRef} className="relative">
            <motion.button
              type="button"
              whileHover={{ scale: 1.03 }}
              whileTap={{ scale: 0.97 }}
              onClick={() => setMenuOpen((o) => !o)}
              aria-expanded={menuOpen}
              aria-haspopup="menu"
              title="More actions"
              className="inline-flex h-10 w-10 items-center justify-center rounded-xl text-ink-500 transition-colors hover:bg-parchment-100/80 hover:text-ink-700"
            >
              <MoreHorizontal className="h-5 w-5" strokeWidth={2} />
            </motion.button>
            {menuOpen ? (
              <div
                role="menu"
                className="absolute right-0 z-40 mt-1 min-w-[13rem] rounded-xl border border-parchment-200/90 bg-parchment-50/95 py-1 shadow-paper backdrop-blur-sm"
              >
                {hasActiveChapter ? (
                  <button
                    type="button"
                    role="menuitem"
                    className={menuButtonClass}
                    onClick={() => {
                      onRegenerate();
                      closeMenu();
                    }}
                    disabled={loading}
                  >
                    <RefreshCw className={`h-4 w-4 shrink-0 ${loading ? "animate-spin" : ""}`} />
                    Regenerate
                  </button>
                ) : null}
                <button
                  type="button"
                  role="menuitem"
                  className={menuButtonClass}
                  onClick={() => {
                    void onCopy();
                    closeMenu();
                  }}
                  disabled={!hasActiveChapter}
                >
                  <Copy className="h-4 w-4 shrink-0" />
                  Copy
                </button>
                <button
                  type="button"
                  role="menuitem"
                  className={menuButtonClass}
                  onClick={() => {
                    onExportMarkdown();
                    closeMenu();
                  }}
                  disabled={!hasActiveChapter}
                >
                  <FileDown className="h-4 w-4 shrink-0" />
                  Export Markdown
                </button>
                <button
                  type="button"
                  role="menuitem"
                  className={menuButtonClass}
                  onClick={() => {
                    onToggleRaw();
                    closeMenu();
                  }}
                >
                  <ScrollText className="h-4 w-4 shrink-0" />
                  {rawOpen ? "Close raw activity" : "View raw activity"}
                </button>
                {!localAIReady ? (
                  <button
                    type="button"
                    role="menuitem"
                    className={menuButtonClass}
                    onClick={() => {
                      onOpenSetup();
                      closeMenu();
                    }}
                  >
                    <Wrench className="h-4 w-4 shrink-0" />
                    Local AI setup
                  </button>
                ) : null}
              </div>
            ) : null}
          </div>
        </div>
      </div>
    </motion.div>
  );
}
