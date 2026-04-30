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
      <div className="mx-auto min-h-screen max-w-7xl px-4 pb-16 pt-12 sm:px-6 lg:px-8">
        {children}
      </div>
    </motion.div>
  );
}
