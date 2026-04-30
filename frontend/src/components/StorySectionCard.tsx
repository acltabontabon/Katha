import { motion, useReducedMotion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { ChevronDown } from "lucide-react";
import { useId, useState } from "react";
import type { LucideIcon } from "lucide-react";
import { cardVariants } from "../lib/motionPresets";

const VISIBLE_DEFAULT = 8;

type Props = {
  title: string;
  items: string[];
  icon: LucideIcon;
  accentClass: string;
  iconWrapClass: string;
  /** How many bullets to show before "Show more" (default 8). */
  visibleCount?: number;
};

export function StorySectionCard({
  title,
  items,
  icon: Icon,
  accentClass,
  iconWrapClass,
  visibleCount,
}: Props) {
  const prefersReducedMotion = useReducedMotion();
  const [expanded, setExpanded] = useState(false);
  const listId = useId();
  const filtered = items.filter(Boolean);
  if (filtered.length === 0) return null;

  const cap = visibleCount ?? VISIBLE_DEFAULT;
  const visible = expanded ? filtered : filtered.slice(0, cap);
  const hasMore = filtered.length > cap;

  return (
    <motion.article
      layout
      variants={cardVariants}
      whileHover={
        prefersReducedMotion
          ? undefined
          : {
              y: -3,
              boxShadow: "0 14px 30px rgba(73, 55, 34, 0.12)",
              transition: { duration: 0.18 },
            }
      }
      className="rounded-2xl border border-parchment-200/90 bg-parchment-50/95 p-5 shadow-paper transition-shadow sm:p-6"
    >
      <div className="flex items-start gap-3">
        <div
          className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-xl ${iconWrapClass}`}
          aria-hidden
        >
          <Icon className={`h-5 w-5 ${accentClass}`} strokeWidth={2} />
        </div>
        <div className="min-w-0 flex-1">
          <h3 className="font-serif text-lg font-semibold text-ink-900">
            {title}
          </h3>
          <ul
            id={listId}
            className="mt-3 space-y-2.5 whitespace-pre-line font-sans text-sm leading-relaxed text-ink-700"
          >
            {visible.map((item, i) => (
              <motion.li
                key={`${title}-${i}-${item.slice(0, 40)}`}
                initial={{ opacity: 0, x: -6 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ delay: i * 0.04 }}
                className="relative pl-3 before:absolute before:left-0 before:top-2.5 before:h-1.5 before:w-1.5 before:rounded-full before:bg-parchment-300"
              >
                {item}
              </motion.li>
            ))}
          </ul>
          <AnimatePresence initial={false}>
            {hasMore && (
              <motion.button
                type="button"
                key="more"
                initial={{ opacity: 0, height: 0 }}
                animate={{ opacity: 1, height: "auto" }}
                exit={{ opacity: 0, height: 0 }}
                onClick={() => setExpanded((e) => !e)}
                whileTap={{ scale: 0.98 }}
                className="mt-4 inline-flex items-center gap-1 font-sans text-sm font-medium text-accent-600 hover:text-accent-500"
                aria-expanded={expanded}
                aria-controls={listId}
              >
                {expanded ? "Show less" : `Show ${filtered.length - cap} more`}
                <motion.span
                  animate={{ rotate: expanded ? 180 : 0 }}
                  transition={{ duration: 0.2 }}
                >
                  <ChevronDown className="h-4 w-4" strokeWidth={2} />
                </motion.span>
              </motion.button>
            )}
          </AnimatePresence>
        </div>
      </div>
    </motion.article>
  );
}
