import { motion } from "framer-motion";
import { BookOpen } from "lucide-react";
import type { ReactNode } from "react";

type Props = {
  /** Upper-right page utility (e.g. overflow menu); not part of the title block. */
  trailing?: ReactNode;
};

export function KathaHeader({ trailing }: Props) {
  return (
    <header className="mb-6 w-full border-b border-parchment-200/60 pb-6">
      <div className="flex w-full min-w-0 flex-wrap items-start justify-between gap-x-4 gap-y-3">
        <div className="flex min-w-0 flex-1 flex-wrap items-start gap-4 pr-2">
          <motion.div
            initial={{ scale: 0.9, opacity: 0 }}
            animate={{ scale: 1, opacity: 1 }}
            transition={{ type: "spring", stiffness: 400, damping: 24 }}
            className="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-parchment-100/85 ring-1 ring-parchment-200/60"
            aria-hidden
          >
            <BookOpen className="h-6 w-6 text-accent-600" strokeWidth={1.5} />
          </motion.div>
          <div className="min-w-0">
            <motion.h1
              initial={{ opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.05 }}
              className="font-serif text-3xl font-semibold tracking-tight text-ink-900 sm:text-4xl"
            >
              Katha
            </motion.h1>
            <motion.p
              initial={{ opacity: 0, y: 4 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.1 }}
              className="mt-2 max-w-md font-sans text-sm leading-relaxed text-ink-500 sm:text-base"
            >
              Your work, told as a story.
            </motion.p>
          </div>
        </div>
        {trailing ? (
          <div className="ml-auto flex h-12 shrink-0 items-center justify-end">{trailing}</div>
        ) : null}
      </div>
    </header>
  );
}
