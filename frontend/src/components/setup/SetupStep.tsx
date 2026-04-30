import { motion, useReducedMotion } from "framer-motion";
import { Check, Circle, Loader2, X } from "lucide-react";

export type SetupStepState = "pending" | "in_progress" | "success" | "failed";

type Props = {
  label: string;
  detail: string;
  state: SetupStepState;
  stepIndex: number;
};

export function SetupStep({ label, detail, state, stepIndex }: Props) {
  const prefersReducedMotion = useReducedMotion();
  const isInProgress = state === "in_progress";
  const isSuccess = state === "success";
  const icon =
    isSuccess ? (
      <motion.div
        initial={prefersReducedMotion ? { opacity: 0 } : { opacity: 0, scale: 0.8 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={
          prefersReducedMotion
            ? { duration: 0.12, delay: stepIndex * 0.02 }
            : { type: "spring", stiffness: 320, damping: 18, delay: stepIndex * 0.05 }
        }
      >
        <Check className="h-4 w-4 text-emerald-600" strokeWidth={2.5} />
      </motion.div>
    ) : state === "failed" ? (
      <X className="h-4 w-4 text-rose-600" strokeWidth={2.5} />
    ) : state === "in_progress" ? (
      <motion.div
        animate={
          prefersReducedMotion
            ? { opacity: 1 }
            : { scale: [1, 1.06, 1], opacity: [1, 0.9, 1] }
        }
        transition={{ duration: 0.8, ease: "easeInOut", repeat: 1 }}
      >
        <Loader2 className="h-4 w-4 text-accent-600" strokeWidth={2.5} />
      </motion.div>
    ) : (
      <Circle className="h-3.5 w-3.5 text-ink-300" strokeWidth={2} />
    );

  return (
    <motion.li
      variants={
        prefersReducedMotion
          ? {
              hidden: { opacity: 0 },
              visible: { opacity: 1, transition: { duration: 0.12 } },
            }
          : {
              hidden: { opacity: 0, y: 8 },
              visible: { opacity: 1, y: 0, transition: { duration: 0.22 } },
            }
      }
      className="flex items-start gap-3 rounded-2xl border border-parchment-200/80 bg-parchment-50/70 px-4 py-3"
    >
      <span
        className={`mt-0.5 inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full ${
          isInProgress ? "bg-accent-100/80" : "bg-parchment-100"
        }`}
      >
        {icon}
      </span>
      <div>
        <p className="text-sm font-medium text-ink-700">{label}</p>
        <p className="text-xs text-ink-400">
          {detail}
          {isInProgress && !prefersReducedMotion ? (
            <motion.span
              initial={{ opacity: 0 }}
              animate={{ opacity: [0.35, 1, 0.35] }}
              transition={{ duration: 0.9, ease: "easeInOut", repeat: 1 }}
            >
              ...
            </motion.span>
          ) : null}
        </p>
      </div>
    </motion.li>
  );
}

