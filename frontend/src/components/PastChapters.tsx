import { motion } from "framer-motion";
import { format, isValid, parseISO } from "date-fns";
import type { KathaEntry } from "../types";
import { themeFromTitle } from "../lib/chapterUtils";

type Props = {
  entries: KathaEntry[];
  active: KathaEntry | null;
  onSelect: (entry: KathaEntry) => void;
  /** Hide title blurb when nested in the mobile drawer (drawer has its own header). */
  embedded?: boolean;
};

function rangeLabel(entry: KathaEntry): string {
  const from = parseISO(entry.range.from);
  const to = parseISO(entry.range.to);
  if (!isValid(from) || !isValid(to)) return "";
  return `${format(from, "MMM d")} – ${format(to, "MMM d, yyyy")}`;
}

export function PastChapters({
  entries,
  active,
  onSelect,
  embedded = false,
}: Props) {
  const compact = entries.length <= 1;
  return (
    <nav aria-label="Past chapters" className={compact ? "space-y-2" : "space-y-3"}>
      {!embedded && (
        <>
          <h2 className="font-serif text-lg font-semibold text-ink-900">
            Past chapters
          </h2>
          <p className="text-xs leading-relaxed text-ink-500">
            Quiet reading history of previous chapters.
          </p>
        </>
      )}
      <ul className={compact ? "space-y-1.5" : "space-y-2"}>
        {entries.map((entry, index) => {
          const selected = active?.id === entry.id;
          const chip = themeFromTitle(entry.title);
          return (
            <li key={entry.id}>
              <motion.button
                type="button"
                initial={{ opacity: 0, x: 6 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ delay: index * 0.04 }}
                whileHover={{ x: 2 }}
                onClick={() => onSelect(entry)}
                className={`w-full rounded-2xl border px-3.5 text-left transition-shadow ${compact ? "py-2.5" : "py-3"} ${
                  selected
                    ? "border-accent-200/80 bg-parchment-200/50 shadow-paper ring-2 ring-accent-200/40"
                    : "border-parchment-200/80 bg-parchment-50/80 hover:border-parchment-300 hover:bg-parchment-100/80 hover:shadow-sm"
                }`}
              >
                <p className="font-serif text-sm font-semibold leading-snug text-ink-900 line-clamp-2">
                  {entry.title}
                </p>
                <p className="mt-1 font-sans text-xs text-ink-500">
                  {rangeLabel(entry)}
                </p>
                {chip && (
                  <span className="mt-2 inline-block rounded-full bg-accent-200/30 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-accent-600">
                    {chip}
                  </span>
                )}
              </motion.button>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
