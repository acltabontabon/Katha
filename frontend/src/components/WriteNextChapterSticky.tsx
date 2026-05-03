import { motion } from "framer-motion";
import { useEffect, useState, type RefObject } from "react";
import { scrollIntoNestedScrollContainer } from "../lib/scrollIntoNestedContainer";
import { AnimatePresence } from "./ui/AnimatePresence";

type Props = {
  /** At least one chapter exists and main shell is showing chapter view. */
  show: boolean;
  sectionRef: RefObject<HTMLElement | null>;
  /** Bumps the observer when the active chapter changes. */
  observeKey: string | undefined;
};

export function WriteNextChapterSticky({ show, sectionRef, observeKey }: Props) {
  const [offscreen, setOffscreen] = useState(false);

  useEffect(() => {
    if (!show) {
      setOffscreen(false);
      return;
    }
    const el = sectionRef.current;
    if (!el) return;
    const io = new IntersectionObserver(
      ([e]) => {
        setOffscreen(Boolean(e && !e.isIntersecting));
      },
      { threshold: 0, rootMargin: "-10% 0px 0px 0px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, [show, observeKey, sectionRef]);

  return (
    <AnimatePresence>
      {show && offscreen ? (
        <motion.button
          key="write-next-chapter"
          type="button"
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0, y: 8 }}
          transition={{ duration: 0.2, ease: "easeOut" }}
          onClick={() => {
            const el = sectionRef.current;
            if (!el) return;
            scrollIntoNestedScrollContainer(el, { behavior: "smooth" });
          }}
          className="fixed bottom-6 right-6 z-[85] rounded-full border border-parchment-200/70 bg-parchment-50/98 px-4 py-2.5 font-sans text-xs font-medium text-ink-700 shadow-paper ring-1 ring-parchment-200/30 transition-colors hover:bg-parchment-100/95 hover:text-ink-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-500/40"
        >
          Open another chapter
        </motion.button>
      ) : null}
    </AnimatePresence>
  );
}
