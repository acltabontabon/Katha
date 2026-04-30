import { motion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { format, isValid, parseISO } from "date-fns";
import { X } from "lucide-react";
import { useMemo, useState } from "react";
import type { KathaEntry } from "../types";

type Props = {
  open: boolean;
  onClose: () => void;
  entry: KathaEntry | null;
};

type Tab = "timeline" | "raw";

export function KathaTimelineDrawer({ open, onClose, entry }: Props) {
  const [tab, setTab] = useState<Tab>("timeline");

  const groups = useMemo(() => {
    if (!entry) return [];
    const map = new Map<string, typeof entry.timeline>();
    for (const item of entry.timeline) {
      const d = parseISO(item.at);
      const key = isValid(d) ? format(d, "EEEE, MMM d, yyyy") : "Unknown date";
      const list = map.get(key) ?? [];
      list.push(item);
      map.set(key, list);
    }
    return Array.from(map.entries());
  }, [entry]);

  return (
    <AnimatePresence>
      {open && (
        <>
          <motion.button
            type="button"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="fixed inset-0 z-40 bg-ink-900/20 backdrop-blur-[2px]"
            aria-label="Close drawer"
            onClick={onClose}
          />
          <motion.aside
            role="dialog"
            aria-modal="true"
            aria-labelledby="evidence-trail-title"
            initial={{ x: "100%" }}
            animate={{ x: 0 }}
            exit={{ x: "100%" }}
            transition={{ type: "spring", stiffness: 320, damping: 34 }}
            className="fixed inset-y-0 right-0 z-50 flex w-full max-w-md flex-col border-l border-parchment-200 bg-parchment-50 shadow-paper"
          >
            <div className="flex items-center justify-between border-b border-parchment-200 px-5 py-4">
              <h2
                id="evidence-trail-title"
                className="font-serif text-lg font-semibold text-ink-900"
              >
                Evidence trail
              </h2>
              <motion.button
                type="button"
                whileHover={{ scale: 1.05 }}
                whileTap={{ scale: 0.95 }}
                onClick={onClose}
                className="rounded-full p-2 text-ink-500 hover:bg-parchment-200/60 hover:text-ink-700"
                aria-label="Close"
              >
                <X className="h-5 w-5" strokeWidth={2} />
              </motion.button>
            </div>

            <div className="px-5 pt-4">
              <p className="mb-3 text-xs leading-relaxed text-ink-500">
                These are the commits and events Katha used as source material.
              </p>
              <div className="inline-flex rounded-full border border-parchment-200 bg-parchment-100/80 p-1">
                {(
                  [
                    { id: "timeline" as const, label: "Timeline" },
                    { id: "raw" as const, label: "Raw lines" },
                  ] as const
                ).map((t) => (
                  <button
                    key={t.id}
                    type="button"
                    onClick={() => setTab(t.id)}
                    className="relative rounded-full px-3 py-1.5 text-sm font-medium"
                  >
                    {tab === t.id && (
                      <motion.span
                        layoutId="drawerTabPill"
                        className="absolute inset-0 rounded-full bg-parchment-50 shadow-sm ring-1 ring-parchment-200/80"
                        transition={{
                          type: "spring",
                          stiffness: 400,
                          damping: 32,
                        }}
                      />
                    )}
                    <span className="relative z-10 text-ink-700">{t.label}</span>
                  </button>
                ))}
              </div>
            </div>

            <div className="flex-1 overflow-y-auto px-5 py-4">
              {!entry && (
                <p className="text-sm text-ink-500">Generate a Katha to see activity.</p>
              )}
              {entry && tab === "timeline" && (
                <div className="space-y-8">
                  {groups.map(([day, items], gi) => (
                    <div key={day}>
                      <p className="font-sans text-xs font-semibold uppercase tracking-wider text-ink-400">
                        {day}
                      </p>
                      <ul className="relative mt-3 space-y-0 border-l border-parchment-200 pl-4">
                        {items.map((item, ii) => (
                          <motion.li
                            key={`${item.at}-${item.label}-${ii}`}
                            initial={{ opacity: 0, x: 8 }}
                            animate={{ opacity: 1, x: 0 }}
                            transition={{ delay: gi * 0.05 + ii * 0.04 }}
                            className="relative pb-6 pl-2 last:pb-0"
                          >
                            <span className="absolute -left-[21px] top-1.5 h-2.5 w-2.5 rounded-full border-2 border-parchment-50 bg-accent-500" />
                            <span className="inline-block rounded-md bg-parchment-200/70 px-2 py-0.5 font-mono text-[10px] font-semibold uppercase tracking-wide text-ink-600">
                              {item.kind}
                            </span>
                            <p className="mt-1.5 text-sm leading-relaxed text-ink-700">
                              {item.label}
                            </p>
                            <p className="mt-0.5 text-xs text-ink-400">
                              {(() => {
                                const d = parseISO(item.at);
                                return isValid(d)
                                  ? format(d, "h:mm a")
                                  : item.at;
                              })()}
                            </p>
                          </motion.li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              )}
              {entry && tab === "raw" && (
                <pre className="whitespace-pre-wrap rounded-2xl border border-parchment-200 bg-parchment-100/50 p-4 font-mono text-xs leading-relaxed text-ink-600">
                  {entry.raw.join("\n")}
                </pre>
              )}
            </div>
          </motion.aside>
        </>
      )}
    </AnimatePresence>
  );
}
