import { motion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { useEffect, useState } from "react";

const phrases = [
  "Reading your GitHub trail...",
  "Finding the fragments of your story...",
  "Writing your Katha...",
];

export function LoadingStoryState() {
  const [i, setI] = useState(0);

  useEffect(() => {
    const t = window.setInterval(() => {
      setI((n) => (n < phrases.length - 1 ? n + 1 : n));
    }, 1400);
    return () => window.clearInterval(t);
  }, []);

  return (
    <div className="space-y-8">
      <div className="rounded-3xl border border-parchment-200/90 bg-parchment-50/90 p-10 shadow-paper">
        <AnimatePresence mode="wait">
          <motion.p
            key={phrases[i]}
            initial={{ opacity: 0, y: 6 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -6 }}
            transition={{ duration: 0.25 }}
            className="font-serif text-xl text-ink-800"
          >
            {phrases[i]}
            <span className="inline-flex translate-y-1 gap-0.5 pl-0.5" aria-hidden>
              {[0, 1, 2].map((d) => (
                <motion.span
                  key={d}
                  className="inline-block h-1 w-1 rounded-full bg-accent-500"
                  animate={{ opacity: [0.3, 1, 0.3] }}
                  transition={{
                    duration: 1.2,
                    repeat: Infinity,
                    delay: d * 0.2,
                  }}
                />
              ))}
            </span>
          </motion.p>
        </AnimatePresence>
        <div className="mt-5 h-1.5 w-full overflow-hidden rounded-full bg-parchment-200/70">
          <motion.div
            className="h-full rounded-full bg-accent-500/80"
            initial={{ width: "16%" }}
            animate={{ width: `${((i + 1) / phrases.length) * 100}%` }}
            transition={{ duration: 0.35, ease: "easeOut" }}
          />
        </div>
        <p className="mt-2 text-sm text-ink-500">This usually takes a moment.</p>
      </div>

      <div className="space-y-4">
        <div className="h-40 animate-pulse rounded-3xl bg-parchment-200/60" />
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="h-36 animate-pulse rounded-2xl bg-parchment-200/50" />
          <div className="h-36 animate-pulse rounded-2xl bg-parchment-200/50" />
        </div>
      </div>
    </div>
  );
}
