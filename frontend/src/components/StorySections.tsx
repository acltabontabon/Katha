import { motion, useReducedMotion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { ChevronDown } from "lucide-react";
import { useState } from "react";
import type { KathaEntry } from "../types";
import { cardContainerVariants } from "../lib/motionPresets";

type Props = {
  entry: KathaEntry;
  revealStage?: number;
  focusMode?: boolean;
};

const EYEBROW =
  "mb-3 text-[10px] font-semibold uppercase tracking-[0.2em] text-ink-400/95 sm:tracking-[0.22em]";

export function StorySections({ entry, revealStage = 4, focusMode = false }: Props) {
  const reduceMotion = useReducedMotion();
  const [openBefore, setOpenBefore] = useState(true);
  const [openShape, setOpenShape] = useState(true);
  const [openLine, setOpenLine] = useState(true);

  const hasFragments = entry.material.fragments.some(
    (f) => f.details.length > 0 || f.source.trim() !== "",
  );
  const shapeText = entry.material.thread.summary.trim();
  const hasShape = shapeText.length > 0;
  const closing = entry.chapter.closingLine?.trim();

  return (
    <AnimatePresence>
      <motion.article
        key={entry.id}
        initial={reduceMotion ? false : { opacity: 0, y: 10 }}
        animate={reduceMotion ? undefined : { opacity: 1, y: 0 }}
        exit={reduceMotion ? undefined : { opacity: 0, y: -6 }}
        transition={{ duration: 0.28 }}
        className={`space-y-10 ${focusMode ? "sm:space-y-12" : ""}`}
      >
        {hasFragments ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 3 ? "visible" : "hidden"}
            className="rounded-3xl border border-parchment-200/60 bg-parchment-50/35 p-6 shadow-paper sm:p-8"
          >
            <button
              type="button"
              onClick={() => setOpenBefore((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={EYEBROW}>Before it became a chapter</p>
                <p className="font-serif text-lg font-semibold text-ink-900">Fragments from your work</p>
              </div>
              <ChevronDown
                className={`mt-1 h-5 w-5 shrink-0 text-ink-400 transition-transform ${openBefore ? "rotate-180" : ""}`}
              />
            </button>
            {openBefore ? (
              <div className="mt-6 space-y-8">
                {entry.material.fragments.map((g) => (
                  <div key={g.source}>
                    <p className="font-mono text-xs font-semibold uppercase tracking-wide text-ink-500">
                      {g.source}
                    </p>
                    {g.label ? <p className="mt-1 text-sm text-ink-600">{g.label}</p> : null}
                    <ul className="mt-3 flex flex-wrap gap-2">
                      {g.details.map((d) => (
                        <li
                          key={d}
                          className="rounded-full border border-parchment-200/70 bg-parchment-50/80 px-3 py-1 font-sans text-xs text-ink-700"
                        >
                          {d}
                        </li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
            ) : null}
          </motion.section>
        ) : null}

        {hasShape ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className="rounded-3xl border border-parchment-200/60 bg-parchment-50/35 p-6 shadow-paper sm:p-8"
          >
            <button
              type="button"
              onClick={() => setOpenShape((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={EYEBROW}>The shape it took</p>
                <p className="font-serif text-lg font-semibold text-ink-900">{entry.material.thread.label}</p>
              </div>
              <ChevronDown
                className={`mt-1 h-5 w-5 shrink-0 text-ink-400 transition-transform ${openShape ? "rotate-180" : ""}`}
              />
            </button>
            {openShape ? (
              <p className="mt-5 whitespace-pre-line font-sans leading-relaxed text-ink-800">{shapeText}</p>
            ) : null}
          </motion.section>
        ) : null}

        {closing ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className="rounded-3xl border border-parchment-200/60 bg-parchment-50/35 p-6 shadow-paper sm:p-8"
          >
            <button
              type="button"
              onClick={() => setOpenLine((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={EYEBROW}>Line to keep</p>
                <p className="font-serif text-lg font-semibold text-ink-900">A phrase worth carrying</p>
              </div>
              <ChevronDown
                className={`mt-1 h-5 w-5 shrink-0 text-ink-400 transition-transform ${openLine ? "rotate-180" : ""}`}
              />
            </button>
            {openLine ? (
              <p className="mt-5 font-serif text-xl font-medium leading-snug text-ink-900">{closing}</p>
            ) : null}
          </motion.section>
        ) : null}
      </motion.article>
    </AnimatePresence>
  );
}
