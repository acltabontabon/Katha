import type { Variants } from "framer-motion";

export const transitionDurations = {
  quick: 0.2,
  base: 0.28,
  reveal: 0.32,
};

export const stagger = {
  cards: 0.1,
  sections: 0.12,
};

export const sceneTransition = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0 },
  exit: { opacity: 0, y: -8 },
  transition: { duration: transitionDurations.base },
};

export const chapterRevealVariants: Variants = {
  hidden: { opacity: 0, y: 10 },
  visible: {
    opacity: 1,
    y: 0,
    transition: {
      duration: transitionDurations.reveal,
      ease: "easeOut",
    },
  },
};

export const cardContainerVariants: Variants = {
  hidden: {},
  visible: {
    transition: {
      staggerChildren: stagger.cards,
      delayChildren: 0.05,
    },
  },
};

export const cardVariants: Variants = {
  hidden: { opacity: 0, scale: 0.98, y: 12 },
  visible: {
    opacity: 1,
    scale: 1,
    y: 0,
    transition: {
      type: "spring",
      stiffness: 360,
      damping: 30,
    },
  },
};

/** Journal blocks: fade/slide only, no scale spring. */
export const cardVariantsQuiet: Variants = {
  hidden: { opacity: 0, y: 10 },
  visible: {
    opacity: 1,
    y: 0,
    transition: { duration: 0.26, ease: "easeOut" },
  },
};
