import { motion } from "framer-motion";
import { Check, Circle, X } from "lucide-react";
import {
  journeyStageLabels,
  journeyStages,
  type JourneyStage,
  type JourneyStepState,
} from "./setupJourney";

type Props = {
  activeStage: JourneyStage;
  failedStage: JourneyStage | null;
  compact?: boolean;
};

export function SetupProgress({ activeStage, failedStage, compact = false }: Props) {
  const activeIndex = journeyStages.indexOf(activeStage);
  const failedIndex = failedStage ? journeyStages.indexOf(failedStage) : -1;
  const visibleStages = compact
    ? journeyStages.filter((_stage, index) => index === activeIndex || index === activeIndex + 1)
    : journeyStages;

  return (
    <ol className="space-y-2">
      {visibleStages.map((stage) => {
        const index = journeyStages.indexOf(stage);
        const state: JourneyStepState =
          failedIndex === index
            ? "failed"
            : index < activeIndex
              ? "complete"
              : index === activeIndex
                ? "active"
                : "pending";
        return (
          <motion.li
            key={stage}
            initial={{ opacity: 0, x: 8 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ duration: 0.22, delay: index * 0.04 }}
            className="flex items-center gap-2 rounded-xl border border-parchment-200/80 bg-parchment-50/80 px-3 py-2"
          >
            <span className="inline-flex h-5 w-5 items-center justify-center rounded-full bg-parchment-100">
              <Marker state={state} />
            </span>
            <span className="text-xs font-medium text-ink-600">
              {journeyStageLabels[stage]}
            </span>
          </motion.li>
        );
      })}
    </ol>
  );
}

function Marker({ state }: { state: JourneyStepState }) {
  if (state === "complete") {
    return <Check className="h-3.5 w-3.5 text-emerald-600" strokeWidth={2.6} />;
  }
  if (state === "failed") {
    return <X className="h-3.5 w-3.5 text-rose-600" strokeWidth={2.6} />;
  }
  if (state === "active") {
    return (
      <motion.span
        initial={{ scale: 0.9, opacity: 0.6 }}
        animate={{ scale: 1, opacity: 1 }}
        transition={{ duration: 0.3 }}
      >
        <Circle className="h-3.5 w-3.5 text-accent-600 fill-accent-600/20" strokeWidth={2.6} />
      </motion.span>
    );
  }
  return <Circle className="h-3.5 w-3.5 text-ink-300" strokeWidth={2.2} />;
}

