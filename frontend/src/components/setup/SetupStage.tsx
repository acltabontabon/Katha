import { motion } from "framer-motion";
import type { ReactNode } from "react";

type Props = {
  title: string;
  body: string;
  status?: string;
  children?: ReactNode;
  /** Tighter header rhythm and fixed intro→form gap for connect-source. */
  rhythm?: "default" | "connect";
};

export function SetupStage({ title, body, status, children, rhythm = "default" }: Props) {
  const connect = rhythm === "connect";
  return (
    <motion.div
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -12 }}
      transition={{ duration: 0.3, ease: "easeOut" }}
      className={connect ? "flex min-w-0 flex-col" : "space-y-4"}
    >
      <div className={connect ? "space-y-3" : "space-y-2"}>
        <h1 className="font-serif text-4xl font-semibold text-ink-900">{title}</h1>
        <p className="max-w-xl text-sm leading-relaxed text-ink-600">{body}</p>
        {status ? <p className="text-xs font-medium text-ink-500">{status}</p> : null}
      </div>
      {connect ? <div className="mt-6 min-w-0">{children}</div> : children}
    </motion.div>
  );
}
