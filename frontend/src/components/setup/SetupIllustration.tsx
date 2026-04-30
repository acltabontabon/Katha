import { motion } from "framer-motion";
import {
  BookOpen,
  Bot,
  CheckCircle2,
  Github,
  HardDriveDownload,
  Search,
} from "lucide-react";
import type { JourneyStage } from "./setupJourney";

type Props = {
  stage: JourneyStage;
};

export function SetupIllustration({ stage }: Props) {
  const Icon = iconForStage(stage);
  const isWelcome = stage === "welcome";
  return (
    <motion.div
      key={stage}
      initial={{ opacity: 0, y: 10, scale: 0.98 }}
      animate={{ opacity: 1, y: 0, scale: 1 }}
      transition={{ duration: 0.32, ease: "easeOut" }}
      className={`flex items-center justify-center rounded-3xl border border-parchment-200/80 bg-gradient-to-br from-parchment-100 to-parchment-50 ${
        isWelcome ? "h-24 shadow-sm" : "h-32 shadow-paper"
      }`}
    >
      <Icon className={`${isWelcome ? "h-9 w-9" : "h-12 w-12"} text-accent-700`} />
    </motion.div>
  );
}

function iconForStage(stage: JourneyStage) {
  switch (stage) {
    case "welcome":
      return BookOpen;
    case "local-ai":
      return Bot;
    case "connect-github":
      return Github;
    case "verify-github":
      return Search;
    case "choose-range":
      return HardDriveDownload;
    case "ready":
      return CheckCircle2;
    default:
      return BookOpen;
  }
}
