import { AnimatePresence as FramerAnimatePresence } from "framer-motion";
import { createElement, type ReactNode } from "react";

/** Mirrors framer-motion `AnimatePresenceProps` without the broken `Element | undefined` JSX return type. */
export type AnimatePresenceProps = {
  children?: ReactNode;
  initial?: boolean;
  custom?: unknown;
  onExitComplete?: () => void;
  presenceAffectsLayout?: boolean;
  mode?: "sync" | "popLayout" | "wait";
  propagate?: boolean;
};

export function AnimatePresence(props: AnimatePresenceProps) {
  return createElement(
    FramerAnimatePresence as unknown as React.ComponentType<AnimatePresenceProps>,
    props,
  );
}
