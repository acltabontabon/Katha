import { motion, useReducedMotion } from "framer-motion";
import { SetupStep, type SetupStepState } from "./SetupStep";

export const setupStepLabels = [
  "Checking local AI",
  "Installing Ollama if needed",
  "Starting Ollama",
  "Downloading lightweight model",
  "Testing story generation",
  "Ready to write your Katha",
] as const;

type Props = {
  activeIndex: number;
  failedIndex: number | null;
  complete: boolean;
  activeMessage?: string;
};

export function SetupProgress({
  activeIndex,
  failedIndex,
  complete,
  activeMessage,
}: Props) {
  const prefersReducedMotion = useReducedMotion();

  return (
    <motion.ol
      className="space-y-2.5"
      initial="hidden"
      animate="visible"
      variants={
        prefersReducedMotion
          ? {
              hidden: { opacity: 0 },
              visible: { opacity: 1, transition: { duration: 0.16 } },
            }
          : {
              hidden: {},
              visible: {
                transition: { staggerChildren: 0.06, delayChildren: 0.04 },
              },
            }
      }
    >
      {setupStepLabels.map((label, index) => {
        let state: SetupStepState = "pending";
        if (complete || index < activeIndex) {
          state = "success";
        } else if (failedIndex === index) {
          state = "failed";
        } else if (index === activeIndex) {
          state = "in_progress";
        }
        return (
          <SetupStep
            key={label}
            label={label}
            detail={
              index === activeIndex && activeMessage
                ? activeMessage
                : friendlyDetail(label)
            }
            stepIndex={index}
            state={state}
          />
        );
      })}
    </motion.ol>
  );
}

function friendlyDetail(label: string): string {
  switch (label) {
    case "Checking local AI":
      return "Looking for Ollama…";
    case "Installing Ollama if needed":
      return "We'll set this up after you click the button.";
    case "Starting Ollama":
      return "Starting your local writer…";
    case "Downloading lightweight model":
      return "Downloading the storytelling model…";
    case "Testing story generation":
      return "Testing a short Katha…";
    default:
      return "Ready. Your work can now be told as a story.";
  }
}

