import { motion, useReducedMotion } from "framer-motion";
import { CheckCircle2 } from "lucide-react";

type Props = {
  onContinue: () => void;
  onTestAgain: () => void;
  testPreview?: string;
  testing: boolean;
};

export function ReadyState({ onContinue, onTestAgain, testPreview, testing }: Props) {
  const prefersReducedMotion = useReducedMotion();

  return (
    <motion.div
      initial={prefersReducedMotion ? { opacity: 0 } : { opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.24, ease: "easeOut" }}
      className="rounded-3xl border border-emerald-200/70 bg-gradient-to-br from-emerald-50/60 to-parchment-50 p-6 shadow-[0_0_0_1px_rgba(16,185,129,0.05),0_14px_28px_rgba(16,185,129,0.08)]"
    >
      <div className="flex items-start gap-3">
        <motion.div
          initial={prefersReducedMotion ? { opacity: 0 } : { scale: 0.8, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          transition={
            prefersReducedMotion
              ? { duration: 0.12 }
              : { type: "spring", stiffness: 280, damping: 16 }
          }
        >
          <CheckCircle2 className="h-6 w-6 text-emerald-600" />
        </motion.div>
        <div className="space-y-3">
          <p className="text-sm font-semibold text-emerald-900">
            Ready. Your work can now be told as a story.
          </p>
          <p className="text-xs text-ink-500">
            We wrote a short test story to make sure everything works.
          </p>
          <div className="rounded-2xl border border-emerald-100 bg-white/60 px-3 py-2">
            <p className="text-sm italic text-ink-600">
              {testPreview ||
                "This confirms your local AI is ready to turn your work into a story."}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={onTestAgain}
              disabled={testing}
              className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-sm disabled:opacity-65"
            >
              {testing ? "Testing..." : "Test again"}
            </button>
            <button
              type="button"
              onClick={onContinue}
              className="inline-flex items-center rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper"
            >
              Continue to Katha
            </button>
          </div>
        </div>
      </div>
    </motion.div>
  );
}

