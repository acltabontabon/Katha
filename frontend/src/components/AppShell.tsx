import { motion } from "framer-motion";
import type { ReactNode } from "react";

type Props = {
  children: ReactNode;
};

export function AppShell({ children }: Props) {
  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.35 }}
      className="min-h-screen overflow-x-hidden overflow-y-auto text-ink-700"
    >
      <div className="mx-auto min-h-screen max-w-6xl px-4 pb-24 pt-10 sm:px-6 sm:pt-12 lg:px-8">
        {children}
      </div>
    </motion.div>
  );
}
