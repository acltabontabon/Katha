import { motion } from "framer-motion";
import {
  Copy,
  FileDown,
  Focus,
  Library,
  MoreHorizontal,
  RefreshCw,
  ScrollText,
  Settings,
  Sparkles,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { rangePhraseForCta } from "../lib/rangeCtaLabel";
import type { RangePreset } from "../types";
import { TimeRangeTabs, type TimeRangeTabsHandle } from "./TimeRangeTabs";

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
  focusMode: boolean;
  onToggleFocusMode: () => void;
  onOpenSetup: () => void;
  onOpenPastChapters: () => void;
  /** Hide past-chapters entry (e.g. focus mode or desktop sidebar visible). */
  showPastChaptersInMenu: boolean;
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
    focusMode,
    onToggleFocusMode,
    onOpenSetup,
    onOpenPastChapters,
    showPastChaptersInMenu,
  } = props;

  const [menuOpen, setMenuOpen] = useState(false);
  const menuWrapRef = useRef<HTMLDivElement>(null);
  const rangeTabsRef = useRef<TimeRangeTabsHandle>(null);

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

  const generateLabel = loading
    ? "Writing…"
    : `Generate Katha for ${rangePhraseForCta(preset, customFrom, customTo)}`;

  const handleGenerateClick = () => {
    if (loading) return;
    if (preset === "custom" && (!customFrom || !customTo)) {
      rangeTabsRef.current?.openCustomRangeEditor();
      return;
    }
    onGenerate();
  };

  const menuButtonClass =
    "flex w-full items-center gap-2 rounded-xl px-3 py-2 text-left text-sm text-ink-600 transition-colors hover:bg-parchment-100/90 active:opacity-80";

  return (
    <motion.div
      initial={{ opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.28 }}
      className="mt-8 border-t border-parchment-200/60 pt-6"
    >
      <div className="flex flex-col gap-4 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
        <div>
          <TimeRangeTabs
            ref={rangeTabsRef}
            preset={preset}
            onPresetChange={onPresetChange}
            customFrom={customFrom}
            customTo={customTo}
            onCustomFromChange={onCustomFromChange}
            onCustomToChange={onCustomToChange}
          />
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <motion.button
            type="button"
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.98 }}
            onClick={handleGenerateClick}
            disabled={loading}
            className="inline-flex max-w-full min-w-0 items-center gap-2 rounded-xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm transition-opacity hover:opacity-95 active:opacity-90 disabled:opacity-55"
          >
            <Sparkles className="h-4 w-4 shrink-0" strokeWidth={2} />
            <span className="min-w-0 truncate sm:whitespace-normal sm:text-balance">{generateLabel}</span>
          </motion.button>

          <div ref={menuWrapRef} className="relative">
            <motion.button
              type="button"
              whileHover={{ scale: 1.04 }}
              whileTap={{ scale: 0.96 }}
              onClick={() => setMenuOpen((o) => !o)}
              aria-expanded={menuOpen}
              aria-haspopup="menu"
              title="More actions"
              className="inline-flex h-10 w-10 items-center justify-center rounded-xl text-ink-500 transition-colors hover:bg-parchment-100/80 hover:text-ink-700 active:opacity-80"
            >
              <MoreHorizontal className="h-5 w-5" strokeWidth={2} />
            </motion.button>
            {menuOpen ? (
              <div
                role="menu"
                className="absolute right-0 z-40 mt-2 min-w-[14rem] rounded-2xl border border-parchment-200/90 bg-parchment-50/95 py-1 shadow-paper backdrop-blur-sm"
              >
                {showPastChaptersInMenu ? (
                  <button
                    type="button"
                    role="menuitem"
                    className={menuButtonClass}
                    onClick={() => {
                      onOpenPastChapters();
                      closeMenu();
                    }}
                  >
                    <Library className="h-4 w-4 shrink-0" />
                    Reading history
                  </button>
                ) : null}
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
                    onToggleFocusMode();
                    closeMenu();
                  }}
                >
                  <Focus className="h-4 w-4 shrink-0" />
                  {focusMode ? "Exit focus mode" : "Focus mode"}
                </button>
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
                  {rawOpen ? "Close evidence trail" : "View evidence trail"}
                </button>
                <button
                  type="button"
                  role="menuitem"
                  className={menuButtonClass}
                  onClick={() => {
                    onOpenSetup();
                    closeMenu();
                  }}
                >
                  <Settings className="h-4 w-4 shrink-0" />
                  Settings & setup
                </button>
              </div>
            ) : null}
          </div>
        </div>
      </div>
    </motion.div>
  );
}
