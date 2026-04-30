import { motion } from "framer-motion";
import {
  Copy,
  FileDown,
  Focus,
  PenLine,
  RefreshCw,
  ScrollText,
  Sparkles,
  Wrench,
} from "lucide-react";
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
  /** When true, primary generate label invites first-time generation (no chapters yet). */
  firstChapterCTA: boolean;
  focusMode: boolean;
  onToggleFocusMode: () => void;
  onOpenSetup: () => void;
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
    firstChapterCTA,
    focusMode,
    onToggleFocusMode,
    onOpenSetup,
  } = props;

  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3 }}
      className={`mb-10 flex flex-col gap-5 rounded-3xl border border-parchment-200/90 bg-parchment-50/90 p-5 shadow-paper sm:p-6 ${focusMode ? "bg-parchment-50/70" : ""}`}
    >
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
        <TimeRangeTabs
          preset={preset}
          onPresetChange={onPresetChange}
          customFrom={customFrom}
          customTo={customTo}
          onCustomFromChange={onCustomFromChange}
          onCustomToChange={onCustomToChange}
        />
        <div />
      </div>

      <div className="flex flex-wrap items-center gap-2 border-t border-parchment-200/80 pt-5">
        <motion.button type="button" whileHover={{ scale: 1.02, y: -1 }} whileTap={{ scale: 0.98 }} onClick={onGenerate} disabled={loading} className="inline-flex items-center gap-2 rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper transition-opacity disabled:opacity-60">
          <Sparkles className="h-4 w-4" strokeWidth={2} />
          {loading ? "Writing..." : firstChapterCTA ? "Generate your first Kata" : "Generate Katha"}
        </motion.button>
        {!focusMode && <motion.button type="button" whileHover={{ scale: 1.02, y: -1 }} whileTap={{ scale: 0.98 }} onClick={onRegenerate} disabled={loading} className="inline-flex items-center gap-2 rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-sm hover:border-accent-200 hover:bg-parchment-100 disabled:opacity-60"><RefreshCw className={`h-4 w-4 ${loading ? "animate-spin" : ""}`} strokeWidth={2} />Regenerate</motion.button>}
        {!focusMode && <motion.button type="button" whileHover={{ scale: 1.02, y: -1 }} whileTap={{ scale: 0.98 }} onClick={onCopy} disabled={!hasActiveChapter} className="inline-flex items-center gap-2 rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-sm hover:border-accent-200 hover:bg-parchment-100 disabled:cursor-not-allowed disabled:opacity-45"><Copy className="h-4 w-4" strokeWidth={2} />Copy</motion.button>}
        {!focusMode && <motion.button type="button" whileHover={{ scale: 1.02, y: -1 }} whileTap={{ scale: 0.98 }} onClick={onExportMarkdown} disabled={!hasActiveChapter} className="inline-flex items-center gap-2 rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-sm hover:border-accent-200 hover:bg-parchment-100 disabled:cursor-not-allowed disabled:opacity-45"><FileDown className="h-4 w-4" strokeWidth={2} />Export Markdown</motion.button>}
        {!focusMode && <motion.button type="button" layout whileHover={{ scale: 1.02, y: -1 }} whileTap={{ scale: 0.98 }} onClick={onToggleRaw} className={`inline-flex items-center gap-2 rounded-2xl border px-4 py-2.5 text-sm font-medium shadow-sm ${rawOpen ? "border-accent-300 bg-accent-200/40 text-accent-600" : "border-parchment-200 bg-parchment-50 text-ink-700 hover:border-accent-200 hover:bg-parchment-100"}`}><ScrollText className="h-4 w-4" strokeWidth={2} />{rawOpen ? "Close raw activity" : "View raw activity"}</motion.button>}
        <motion.button type="button" layout whileHover={{ scale: 1.02, y: -1 }} whileTap={{ scale: 0.97 }} onClick={onToggleFocusMode} className={`inline-flex items-center gap-2 rounded-2xl border px-4 py-2.5 text-sm font-medium shadow-sm ${focusMode ? "border-accent-300 bg-accent-200/40 text-accent-700" : "border-parchment-200 bg-parchment-50 text-ink-700 hover:border-accent-200 hover:bg-parchment-100"}`}><Focus className="h-4 w-4" strokeWidth={2} />{focusMode ? "Exit Focus Mode" : "Focus Mode"}</motion.button>
        <motion.button type="button" whileHover={{ scale: 1.02, y: -1 }} whileTap={{ scale: 0.98 }} onClick={onOpenSetup} className="inline-flex items-center gap-2 rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-sm hover:border-accent-200 hover:bg-parchment-100"><Wrench className="h-4 w-4" strokeWidth={2} />Local AI setup</motion.button>
        <span className={`hidden items-center gap-1 text-xs sm:inline-flex ${focusMode ? "text-ink-300" : "text-ink-400"}`}>
          <PenLine className="h-3.5 w-3.5" strokeWidth={2} />
          GitHub activity
        </span>
      </div>
    </motion.div>
  );
}
