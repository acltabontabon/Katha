import { motion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { X } from "lucide-react";
import type { KathaEntry } from "../types";
import { fragmentProjectDisplayName, joinFragmentDetails } from "../lib/fragmentDisplay";
import { humanizeFragmentSourceName } from "../lib/postStory";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

type Props = {
  open: boolean;
  onClose: () => void;
  entry: KathaEntry | null;
};

export function KathaTimelineDrawer({ open, onClose, entry }: Props) {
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
            <div className="shrink-0">
              <div className="flex items-center justify-between px-5 py-4">
                <h2
                  id="evidence-trail-title"
                  className="font-serif text-lg font-semibold text-ink-900"
                >
                  Source material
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
              <KathaArchiveDivider variant="compact" />
            </div>

            <div className="flex-1 overflow-y-auto px-5 py-4">
              {!entry && (
                <p className="text-sm text-ink-500">Generate a Katha to see source slips.</p>
              )}
              {entry && (
                <div className="space-y-5 text-sm leading-relaxed text-ink-700">
                  {entry.material.fragments.map((f) => {
                    const name = humanizeFragmentSourceName(f) ?? fragmentProjectDisplayName(f);
                    const line = joinFragmentDetails(f.details);
                    const fullPath = f.source?.trim();
                    const tip = fullPath && fullPath.toLowerCase() !== name.toLowerCase() ? fullPath : undefined;
                    return (
                      <div key={f.source || name}>
                        <p className="font-serif text-[13px] font-semibold text-ink-800" title={tip}>
                          {name}
                        </p>
                        {line ? <p className="mt-1 font-sans text-[13px] text-ink-600">{line}</p> : null}
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          </motion.aside>
        </>
      )}
    </AnimatePresence>
  );
}
