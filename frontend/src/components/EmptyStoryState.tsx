import { motion } from "framer-motion";
import { BookMarked } from "lucide-react";

type Props = {
  onGenerate: () => void;
};

export function EmptyStoryState({ onGenerate }: Props) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      className="flex flex-col items-center justify-center rounded-3xl border border-dashed border-parchment-300 bg-parchment-50/80 px-8 py-16 text-center shadow-inner"
    >
      <div className="mb-6 flex h-16 w-16 items-center justify-center rounded-2xl bg-parchment-200/60 text-accent-600">
        <BookMarked className="h-8 w-8" strokeWidth={1.5} />
      </div>
      <h2 className="font-serif text-2xl font-semibold text-ink-900">
        Your first chapter awaits
      </h2>
      <p className="mt-3 max-w-md font-sans text-sm leading-relaxed text-ink-500">
        Generate your first Katha from your real GitHub activity and see your work as
        a readable story, not a wall of logs.
      </p>
      <motion.button
        type="button"
        whileHover={{ scale: 1.02, y: -1 }}
        whileTap={{ scale: 0.98 }}
        onClick={onGenerate}
        className="mt-8 rounded-2xl bg-accent-600 px-6 py-3 text-sm font-semibold text-white shadow-paper"
      >
        Generate your first Kata
      </motion.button>
    </motion.div>
  );
}
