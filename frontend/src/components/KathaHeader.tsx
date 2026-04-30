import { motion } from "framer-motion";
import { BookOpen, Library } from "lucide-react";

type Props = {
  onOpenPastChapters?: () => void;
  hidePastChaptersButton?: boolean;
};

export function KathaHeader({
  onOpenPastChapters,
  hidePastChaptersButton = false,
}: Props) {
  return (
    <header className="mb-8 border-b border-parchment-200/80 pb-8">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex items-start gap-4">
          <motion.div
            initial={{ scale: 0.9, opacity: 0 }}
            animate={{ scale: 1, opacity: 1 }}
            transition={{ type: "spring", stiffness: 400, damping: 24 }}
            className="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-parchment-100 shadow-paper ring-1 ring-parchment-200/60"
            aria-hidden
          >
            <BookOpen className="h-7 w-7 text-accent-600" strokeWidth={1.5} />
          </motion.div>
          <div>
            <motion.h1
              initial={{ opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.05 }}
              className="font-serif text-4xl font-semibold tracking-tight text-ink-900 sm:text-5xl"
            >
              Katha
            </motion.h1>
            <motion.p
              initial={{ opacity: 0, y: 4 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.1 }}
              className="mt-2 max-w-md font-sans text-base text-ink-500"
            >
              Your work, told as a story.
            </motion.p>
          </div>
        </div>
        {!hidePastChaptersButton && (
          <motion.button
            type="button"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.15 }}
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.98 }}
            onClick={onOpenPastChapters}
            className="flex items-center gap-2 rounded-full border border-parchment-200 bg-parchment-50/80 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-paper transition-colors hover:border-accent-200 hover:bg-parchment-100 xl:hidden"
            aria-label="Open past chapters"
          >
            <Library className="h-4 w-4 text-accent-600" strokeWidth={2} />
            Past chapters
          </motion.button>
        )}
      </div>
    </header>
  );
}
