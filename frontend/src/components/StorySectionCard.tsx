import { motion, useReducedMotion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { ChevronDown } from "lucide-react";
import { useId, useState } from "react";
import type { LucideIcon } from "lucide-react";
import { cardVariants } from "../lib/motionPresets";

const VISIBLE_DEFAULT = 3;

type Props = {
  title: string;
  items: string[];
  icon: LucideIcon;
  accentClass: string;
  iconWrapClass: string;
  /** How many bullets to show before "Show more" (default 3). */
  visibleCount?: number;
  /** Lighter journal layout vs dashboard card. */
  variant?: "card" | "journal";
  /** Optional muted line below the list (e.g. multi-repo rollup). */
  footer?: string;
};

export function StorySectionCard({
  title,
  items,
  icon: Icon,
  accentClass,
  iconWrapClass,
  visibleCount,
  variant = "card",
  footer,
}: Props) {
  const prefersReducedMotion = useReducedMotion();
  const [expanded, setExpanded] = useState(false);
  const listId = useId();
  const filtered = items.filter(Boolean);
  const footerText = footer?.trim() ?? "";
  if (filtered.length === 0 && footerText === "") return null;

  const cap = visibleCount ?? VISIBLE_DEFAULT;
  const visible = expanded ? filtered : filtered.slice(0, cap);
  const hasMore = filtered.length > cap;

  const isJournal = variant === "journal";

  return (
    <motion.article
      layout
      variants={cardVariants}
      whileHover={
        prefersReducedMotion
          ? undefined
          : isJournal
            ? { y: -2, transition: { duration: 0.2 } }
            : {
                y: -3,
                boxShadow: "0 14px 30px rgba(73, 55, 34, 0.12)",
                transition: { duration: 0.18 },
              }
      }
      className={
        isJournal
          ? "rounded-2xl border border-parchment-200/40 bg-parchment-50/40 px-5 py-5 sm:px-6 sm:py-6"
          : "rounded-2xl border border-parchment-200/90 bg-parchment-50/95 p-5 shadow-paper transition-shadow sm:p-6"
      }
    >
      <div className="flex items-start gap-3">
        <div
          className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ${iconWrapClass}`}
          aria-hidden
        >
          <Icon className={`h-[1.125rem] w-[1.125rem] ${accentClass}`} strokeWidth={2} />
        </div>
        <div className="min-w-0 flex-1">
          <h3 className="font-serif text-lg font-semibold leading-snug text-ink-900">
            {title}
          </h3>
          {filtered.length > 0 ? (
            <ul
              id={listId}
              className="mt-4 space-y-3 whitespace-pre-line font-sans text-sm leading-[1.65] text-ink-700"
            >
              {visible.map((item, i) => (
                <motion.li
                  key={`${title}-${i}-${item.slice(0, 40)}`}
                  initial={{ opacity: 0, x: -6 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ delay: i * 0.06 }}
                  className="relative pl-3 before:absolute before:left-0 before:top-2.5 before:h-1.5 before:w-1.5 before:rounded-full before:bg-parchment-300/90"
                >
                  {item}
                </motion.li>
              ))}
            </ul>
          ) : null}
          {footerText ? (
            <p className="mt-3 font-sans text-xs leading-relaxed text-ink-500">{footerText}</p>
          ) : null}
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
                className="mt-4 inline-flex items-center gap-1 font-sans text-sm font-medium text-accent-600 hover:text-accent-500 active:opacity-80"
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
