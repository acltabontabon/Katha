import { motion, useReducedMotion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { ChevronDown } from "lucide-react";
import { useMemo, useState } from "react";
import type { KathaEntry } from "../types";
import { fragmentProjectDisplayName, joinFragmentDetails, threadOverlapsMainChapter } from "../lib/fragmentDisplay";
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

  const fragmentGroups = useMemo(
    () =>
      entry.material.fragments.filter(
        (f) => f.details.some((d) => d.trim() !== "") || f.source.trim() !== "",
      ),
    [entry.material.fragments],
  );

  const shapeText = entry.material.thread.summary.trim();
  const showShape = shapeText.length > 0 && !threadOverlapsMainChapter(entry);
  const closing = entry.chapter.closingLine?.trim();
  const manyFragments = fragmentGroups.length >= 3;
  const sectionPad = manyFragments ? "p-5 sm:p-6" : "p-4 sm:p-5";
  const innerGap = manyFragments ? "space-y-6" : "space-y-4";

  return (
    <AnimatePresence>
      <motion.article
        key={entry.id}
        initial={reduceMotion ? false : { opacity: 0, y: 10 }}
        animate={reduceMotion ? undefined : { opacity: 1, y: 0 }}
        exit={reduceMotion ? undefined : { opacity: 0, y: -6 }}
        transition={{ duration: 0.28 }}
        className={`space-y-6 ${focusMode ? "sm:space-y-8" : ""}`}
      >
        {fragmentGroups.length > 0 ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 3 ? "visible" : "hidden"}
            className={`rounded-2xl border border-parchment-200/50 bg-parchment-50/25 ${sectionPad} shadow-paper`}
          >
            <button
              type="button"
              onClick={() => setOpenBefore((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={EYEBROW}>Before it became a chapter</p>
                <p className="font-serif text-base font-semibold text-ink-900 sm:text-lg">Fragments from your work</p>
              </div>
              <ChevronDown
                className={`mt-1 h-5 w-5 shrink-0 text-ink-400 transition-transform ${openBefore ? "rotate-180" : ""}`}
              />
            </button>
            {openBefore ? (
              <div className={`mt-4 ${innerGap} text-sm leading-relaxed text-ink-700`}>
                {fragmentGroups.map((g) => {
                  const name = fragmentProjectDisplayName(g);
                  const line = joinFragmentDetails(g.details);
                  const fullPath = g.source?.trim();
                  const pathTooltip = fullPath && fullPath.toLowerCase() !== name.toLowerCase() ? fullPath : undefined;
                  return (
                    <div key={g.source || name}>
                      <p
                        className="font-serif text-[13px] font-semibold tracking-tight text-ink-800"
                        title={pathTooltip}
                      >
                        {name}
                      </p>
                      {line ? (
                        <p className="mt-1.5 font-sans text-[13px] leading-snug text-ink-600">{line}</p>
                      ) : null}
                    </div>
                  );
                })}
              </div>
            ) : null}
          </motion.section>
        ) : null}

        {showShape ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className={`rounded-2xl border border-parchment-200/50 bg-parchment-50/25 ${sectionPad} shadow-paper`}
          >
            <button
              type="button"
              onClick={() => setOpenShape((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={EYEBROW}>The shape it took</p>
                <p className="font-serif text-base font-semibold text-ink-900 sm:text-lg">{entry.material.thread.label}</p>
              </div>
              <ChevronDown
                className={`mt-1 h-5 w-5 shrink-0 text-ink-400 transition-transform ${openShape ? "rotate-180" : ""}`}
              />
            </button>
            {openShape ? (
              <p className="mt-3 whitespace-pre-line font-sans text-[13px] leading-relaxed text-ink-700 sm:text-sm">{shapeText}</p>
            ) : null}
          </motion.section>
        ) : null}

        {closing ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className={`rounded-2xl border border-parchment-200/50 bg-parchment-50/25 ${sectionPad} shadow-paper`}
          >
            <button
              type="button"
              onClick={() => setOpenLine((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={EYEBROW}>Line to keep</p>
                <p className="font-serif text-base font-semibold text-ink-900 sm:text-lg">A phrase worth carrying</p>
              </div>
              <ChevronDown
                className={`mt-1 h-5 w-5 shrink-0 text-ink-400 transition-transform ${openLine ? "rotate-180" : ""}`}
              />
            </button>
            {openLine ? (
              <p className="mt-3 font-serif text-lg font-medium leading-snug text-ink-900 sm:text-xl">{closing}</p>
            ) : null}
          </motion.section>
        ) : null}
      </motion.article>
    </AnimatePresence>
  );
}
