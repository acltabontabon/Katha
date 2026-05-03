import { motion, useReducedMotion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { Bookmark, ChevronDown, CornerDownRight, Lightbulb, ListOrdered, Sparkles } from "lucide-react";
import { useMemo, useState, type ReactNode } from "react";
import type { KathaEntry } from "../types";
import { resolvePostMemoryView } from "../lib/carryForwardView";
import { deriveWritingMode } from "../lib/postStory";
import { cardContainerVariants } from "../lib/motionPresets";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

type Props = {
  entry: KathaEntry;
  revealStage?: number;
  focusMode?: boolean;
};

const EYEBROW =
  "mb-1.5 text-[10px] font-semibold uppercase tracking-[0.2em] text-ink-400/95 sm:tracking-[0.22em]";

const CF_GRID = "grid grid-cols-[auto_1fr] items-start gap-x-1.5 gap-y-1";

const CF_SUBHEAD =
  "font-sans text-[11px] font-semibold tracking-wide text-ink-500/90 leading-snug pt-0.5";

const CF_COL2 = "col-start-2 min-w-0";

const ICON_SUB = "mt-0.5 h-3.5 w-3.5 shrink-0 text-ink-500/75";

/** Softer than `EYEBROW` — closing line disclosure. */
const LINE_TO_KEEP_LABEL =
  "mb-0 text-[10px] font-medium uppercase tracking-[0.18em] text-ink-400/80 sm:tracking-[0.2em]";

const LINE_TO_KEEP_QUOTE =
  "mt-2 font-serif text-[1.0625rem] font-normal leading-[1.65] text-ink-700/85 sm:text-[1.125rem]";

/** Width/padding come from `App` reading shell; keep vertical rhythm only here. */
const MARGINALIA = "mt-5 w-full sm:mt-6";

function ProseRow({ icon: Icon, label, children }: { icon: typeof Bookmark; label: string; children: ReactNode }) {
  return (
    <div className={CF_GRID}>
      <Icon className={ICON_SUB} strokeWidth={1.5} aria-hidden />
      <span className={CF_SUBHEAD}>{label}</span>
      <div className={`${CF_COL2} font-sans text-[13px] leading-relaxed text-ink-700/90 sm:text-[14px]`}>{children}</div>
    </div>
  );
}

export function StorySections({ entry, revealStage = 4, focusMode = false }: Props) {
  const reduceMotion = useReducedMotion();
  const [openLine, setOpenLine] = useState(true);

  const mode = useMemo(() => deriveWritingMode(entry), [entry]);

  const pmView = useMemo(() => resolvePostMemoryView(entry, mode), [entry, mode]);
  const closing = entry.chapter.closingLine?.trim();

  const sectionEyebrow =
    pmView?.kind === "field_note"
      ? "Takeaway"
      : pmView?.kind === "chapter"
        ? "Memory made useful"
        : pmView?.kind === "arc"
          ? "Carry it forward"
          : "";

  return (
    <AnimatePresence>
      <motion.article
        key={entry.id}
        initial={reduceMotion ? false : { opacity: 0, y: 10 }}
        animate={reduceMotion ? undefined : { opacity: 1, y: 0 }}
        exit={reduceMotion ? undefined : { opacity: 0, y: -6 }}
        transition={{ duration: 0.28 }}
        className={`${MARGINALIA} space-y-3 ${focusMode ? "sm:space-y-4" : ""}`}
      >
        <KathaArchiveDivider className="mb-3 sm:mb-4" />

        {pmView ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className="space-y-3 rounded-sm border-l-2 border-accent-500/18 bg-parchment-100/40 py-3 pl-3 pr-3 sm:pl-4"
          >
            <div className={CF_GRID}>
              <Bookmark className={ICON_SUB} strokeWidth={1.5} aria-hidden />
              <p className={`${EYEBROW} mb-0`}>{sectionEyebrow}</p>
            </div>

            {pmView.kind === "field_note" ? (
              <>
                <p className="font-sans text-[14px] leading-relaxed text-ink-700/90 sm:text-[15px]">{pmView.takeaway}</p>
                <ProseRow icon={ListOrdered} label="Keep going with">
                  <p className="text-[13px] leading-relaxed text-ink-700/88">{pmView.keepGoingWith.join(" · ")}</p>
                </ProseRow>
              </>
            ) : null}

            {pmView.kind === "chapter" ? (
              <>
                <ProseRow icon={Sparkles} label="What moved forward">
                  {pmView.whatMovedForward}
                </ProseRow>
                <ProseRow icon={Lightbulb} label="Why it mattered">
                  {pmView.whyItMattered}
                </ProseRow>
                {pmView.whatToContinue?.trim() ? (
                  <ProseRow icon={CornerDownRight} label="What to continue">
                    {pmView.whatToContinue}
                  </ProseRow>
                ) : null}
              </>
            ) : null}

            {pmView.kind === "arc" ? (
              <>
                <ProseRow icon={Lightbulb} label="In one sentence">
                  {pmView.oneSentence}
                </ProseRow>
                <ProseRow icon={Sparkles} label="What moved forward">
                  <ul className="list-disc space-y-1 pl-4 text-[13px] leading-relaxed text-ink-700/88">
                    {pmView.lines.map((line) => (
                      <li key={line}>{line}</li>
                    ))}
                  </ul>
                </ProseRow>
                {pmView.whatThisSays?.trim() ? (
                  <ProseRow icon={Bookmark} label="What this says">
                    {pmView.whatThisSays}
                  </ProseRow>
                ) : null}
                {pmView.whatToContinue?.trim() ? (
                  <ProseRow icon={CornerDownRight} label="What to continue">
                    {pmView.whatToContinue}
                  </ProseRow>
                ) : null}
              </>
            ) : null}

            {closing ? (
              <div className="mt-3 border-t border-parchment-200/42 pt-3 sm:mt-4 sm:pt-4">
                <button
                  type="button"
                  onClick={() => setOpenLine((v) => !v)}
                  className="flex w-full items-start justify-between gap-3 text-left"
                >
                  <div>
                    <p className={LINE_TO_KEEP_LABEL}>Line to keep</p>
                  </div>
                  <ChevronDown
                    className={`mt-0.5 h-4 w-4 shrink-0 text-ink-500/70 transition-transform ${openLine ? "rotate-180" : ""}`}
                  />
                </button>
                {openLine ? <p className={LINE_TO_KEEP_QUOTE}>{closing}</p> : null}
              </div>
            ) : null}
          </motion.section>
        ) : null}

        {closing && !pmView ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className="pt-2"
          >
            <KathaArchiveDivider className="mb-4" />
            <button
              type="button"
              onClick={() => setOpenLine((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={LINE_TO_KEEP_LABEL}>Line to keep</p>
              </div>
              <ChevronDown
                className={`mt-0.5 h-4 w-4 shrink-0 text-ink-500/70 transition-transform ${openLine ? "rotate-180" : ""}`}
              />
            </button>
            {openLine ? <p className={LINE_TO_KEEP_QUOTE}>{closing}</p> : null}
          </motion.section>
        ) : null}
      </motion.article>
    </AnimatePresence>
  );
}
