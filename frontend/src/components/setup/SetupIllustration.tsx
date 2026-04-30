import { motion } from "framer-motion";
import {
  BookOpen,
  Bot,
  CheckCircle2,
  Feather,
  HardDriveDownload,
  PlayCircle,
  Search,
} from "lucide-react";
import type { JourneyStage } from "./setupJourney";

type Props = {
  stage: JourneyStage;
};

export function SetupIllustration({ stage }: Props) {
  const Icon = iconForStage(stage);
  return (
    <motion.div
      key={stage}
      initial={{ opacity: 0, y: 10, scale: 0.98 }}
      animate={{ opacity: 1, y: 0, scale: 1 }}
      transition={{ duration: 0.32, ease: "easeOut" }}
      className="flex h-36 items-center justify-center rounded-3xl border border-parchment-200/90 bg-gradient-to-br from-parchment-100 to-parchment-50 shadow-paper"
    >
      <Icon className="h-12 w-12 text-accent-700" />
    </motion.div>
  );
}

function iconForStage(stage: JourneyStage) {
  switch (stage) {
    case "welcome":
      return BookOpen;
    case "check":
      return Search;
    case "install":
      return Bot;
    case "start":
      return PlayCircle;
    case "model":
      return HardDriveDownload;
    case "test":
      return Feather;
    case "ready":
      return CheckCircle2;
    default:
      return BookOpen;
  }
}
