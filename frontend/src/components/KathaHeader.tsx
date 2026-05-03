import { motion } from "framer-motion";
import { BookOpen } from "lucide-react";
import type { ReactNode } from "react";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

type Props = {
  /** Upper-right page utility (e.g. overflow menu); not part of the title block. */
  trailing?: ReactNode;
  /** Application SemVer from the backend (empty until loaded). */
  version?: string;
};

export function KathaHeader({ trailing, version }: Props) {
  return (
    <header className="mb-6 w-full px-4 pb-6 sm:px-5">
      <div className="flex w-full min-w-0 flex-wrap items-start justify-between gap-x-4 gap-y-3">
        <div className="flex min-w-0 flex-1 flex-wrap items-start gap-4 pr-2">
          <motion.div
            initial={{ opacity: 0, y: 4 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.28, ease: "easeOut" }}
            className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border border-parchment-200/40 bg-parchment-100/40 shadow-[inset_0_1px_0_rgba(255,255,255,.5)]"
            aria-hidden
          >
            <BookOpen className="h-5 w-5 text-ink-500/85" strokeWidth={1.35} />
          </motion.div>
          <div className="flex min-w-0 flex-col gap-1">
            <motion.h1
              initial={{ opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.04, duration: 0.28 }}
              className="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-0 leading-none font-serif text-3xl font-semibold tracking-tight text-ink-900 sm:text-4xl"
            >
              <span className="shrink-0">Katha</span>
              {version ? (
                <span
                  className="shrink-0 font-sans text-[10px] font-normal tabular-nums tracking-wide text-ink-400/55 sm:text-[11px]"
                  aria-label={`Application version ${version}`}
                >
                  v{version}
                </span>
              ) : null}
            </motion.h1>
            <motion.p
              initial={{ opacity: 0, y: 4 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.08, duration: 0.28 }}
              className="max-w-lg font-sans text-sm leading-relaxed text-ink-500/95 sm:text-[0.95rem]"
            >
              Your work already has a story—hidden in commits, notes, and fixes. Katha gathers those
              fragments and shapes them into a chapter you can revisit when it matters.
            </motion.p>
          </div>
        </div>
        {trailing ? (
          <div className="ml-auto flex h-11 shrink-0 items-center justify-end">{trailing}</div>
        ) : null}
      </div>
      <KathaArchiveDivider className="mt-6" />
    </header>
  );
}
