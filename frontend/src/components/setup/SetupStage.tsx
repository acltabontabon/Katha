import { motion } from "framer-motion";
import type { ReactNode } from "react";

type Props = {
  title: string;
  body: string;
  status?: string;
  children?: ReactNode;
};

export function SetupStage({ title, body, status, children }: Props) {
  return (
    <motion.div
      initial={{ opacity: 0, x: 10 }}
      animate={{ opacity: 1, x: 0 }}
      exit={{ opacity: 0, x: -10 }}
      transition={{ duration: 0.24, ease: "easeOut" }}
      className="space-y-4"
    >
      <div className="space-y-2">
        <h1 className="font-serif text-4xl font-semibold text-ink-900">{title}</h1>
        <p className="max-w-xl text-sm text-ink-600">{body}</p>
        {status ? <p className="text-xs font-medium text-ink-500">{status}</p> : null}
      </div>
      {children}
    </motion.div>
  );
}
