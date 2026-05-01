import { motion, useReducedMotion, type Variants } from "framer-motion";
import { useMemo, type ReactNode } from "react";
import { AnimatePresence } from "./ui/AnimatePresence";
import type { PageTurnDirection } from "../lib/chapterPageTurn";

const SLIDE_PX = 14;
const ROTATE_Y = 1.1;
const DURATION_OUT = 0.22;
const DURATION_IN = 0.28;
const EASE_OUT: [number, number, number, number] = [0.33, 0, 0.22, 1];
const EASE_IN_OUT: [number, number, number, number] = [0.45, 0, 0.55, 1];

type Props = {
  chapterId: string;
  direction: PageTurnDirection;
  children: ReactNode;
  className?: string;
};

function variantsReduced(): Variants {
  return {
    initial: { opacity: 0 },
    animate: {
      opacity: 1,
      transition: { duration: 0.2, ease: "easeOut" },
    },
    exit: {
      opacity: 0,
      transition: { duration: 0.16, ease: "easeIn" },
    },
  };
}

function variantsJournal(): Variants {
  return {
    initial: (dir: PageTurnDirection) => ({
      opacity: 0,
      x: dir * SLIDE_PX,
      rotateY: -dir * ROTATE_Y,
    }),
    animate: {
      opacity: 1,
      x: 0,
      rotateY: 0,
      transition: { duration: DURATION_IN, ease: EASE_OUT },
    },
    exit: (dir: PageTurnDirection) => ({
      opacity: 0,
      x: -dir * SLIDE_PX,
      rotateY: dir * ROTATE_Y,
      transition: { duration: DURATION_OUT, ease: EASE_IN_OUT },
    }),
  };
}

/**
 * Subtle journal-style transition for the main chapter reading block only.
 * Forward (+1): outgoing page moves left; incoming arrives from the right.
 */
export function ChapterPageTransition({ chapterId, direction, children, className }: Props) {
  const reduceMotion = useReducedMotion();
  const variants = useMemo(
    () => (reduceMotion ? variantsReduced() : variantsJournal()),
    [reduceMotion],
  );

  const inner = (
    <AnimatePresence mode="wait" initial={false} custom={direction}>
      <motion.div
        key={chapterId}
        custom={direction}
        variants={variants}
        initial="initial"
        animate="animate"
        exit="exit"
        className={["space-y-0", className].filter(Boolean).join(" ")}
        style={
          reduceMotion
            ? undefined
            : {
                transformStyle: "preserve-3d" as const,
                transformOrigin: "50% 50%",
              }
        }
      >
        {children}
      </motion.div>
    </AnimatePresence>
  );

  if (reduceMotion) {
    return inner;
  }

  return (
    <div className="min-w-0 [perspective:1200px]">{inner}</div>
  );
}
