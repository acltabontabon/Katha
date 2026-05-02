import { motion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { X } from "lucide-react";
import type { ChapterSummary, KathaEntry } from "../types";
import { PastChapters } from "./PastChapters";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

type Props = {
  open: boolean;
  onClose: () => void;
  summaries: ChapterSummary[];
  active: KathaEntry | null;
  onSelectChapter: (id: string) => void;
};

export function PastChaptersDrawer({
  open,
  onClose,
  summaries,
  active,
  onSelectChapter,
}: Props) {
  return (
    <AnimatePresence>
      {open && (
        <>
          <motion.button
            type="button"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-40 bg-ink-900/20 backdrop-blur-[2px] xl:hidden"
            aria-label="Close reading history"
            onClick={onClose}
          />
          <motion.aside
            role="dialog"
            aria-modal="true"
            aria-labelledby="past-chapters-drawer-title"
            initial={{ x: "-100%" }}
            animate={{ x: 0 }}
            exit={{ x: "-100%" }}
            transition={{ type: "spring", stiffness: 320, damping: 34 }}
            className="fixed inset-y-0 left-0 z-50 flex w-full max-w-sm flex-col border-r border-parchment-200/40 bg-parchment-50/95 shadow-[0_1px_0_rgba(31,26,20,.04),0_12px_40px_-16px_rgba(31,26,20,.1)] backdrop-blur-[2px] xl:hidden"
          >
            <div className="shrink-0">
              <div className="flex items-center justify-between px-4 py-3">
                <h2
                  id="past-chapters-drawer-title"
                  className="font-serif text-base font-medium text-ink-800"
                >
                  Earlier in your story
                </h2>
                <motion.button
                  type="button"
                  whileHover={{ scale: 1.05 }}
                  whileTap={{ scale: 0.95 }}
                  onClick={onClose}
                  className="rounded-full p-2 text-ink-500 hover:bg-parchment-200/60"
                  aria-label="Close"
                >
                  <X className="h-5 w-5" strokeWidth={2} />
                </motion.button>
              </div>
              <KathaArchiveDivider variant="compact" />
            </div>
            <div className="flex-1 overflow-y-auto p-4">
              <PastChapters
                embedded
                summaries={summaries}
                active={active}
                onSelectChapter={(id) => {
                  onSelectChapter(id);
                  onClose();
                }}
              />
            </div>
          </motion.aside>
        </>
      )}
    </AnimatePresence>
  );
}
