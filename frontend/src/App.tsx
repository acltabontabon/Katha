import { motion } from "framer-motion";
import { AnimatePresence } from "./components/ui/AnimatePresence";
import { useCallback, useEffect, useState } from "react";
import { History, WriteKatha } from "../wailsjs/go/main/App";
import { AppShell } from "./components/AppShell";
import { ChapterHero } from "./components/ChapterHero";
import { EmptyStoryState } from "./components/EmptyStoryState";
import { KathaHeader } from "./components/KathaHeader";
import { KathaTimelineDrawer } from "./components/KathaTimelineDrawer";
import { LoadingStoryState } from "./components/LoadingStoryState";
import { PastChapters } from "./components/PastChapters";
import { PastChaptersDrawer } from "./components/PastChaptersDrawer";
import { StorySections } from "./components/StorySections";
import { Toolbar } from "./components/ToolbarMotion";
import { buildKathaMarkdown } from "./lib/buildKathaMarkdown";
import { sceneTransition } from "./lib/motionPresets";
import type { KathaEntry, MockTheme, RangePreset } from "./types";

function App() {
  const [preset, setPreset] = useState<RangePreset>("weekly");
  const [customFrom, setCustomFrom] = useState("");
  const [customTo, setCustomTo] = useState("");
  const [loading, setLoading] = useState(false);
  const [rawOpen, setRawOpen] = useState(false);
  const [pastDrawerOpen, setPastDrawerOpen] = useState(false);
  const [active, setActive] = useState<KathaEntry | null>(null);
  const [entries, setEntries] = useState<KathaEntry[]>([]);
  const [error, setError] = useState("");
  const [mockTheme, setMockTheme] = useState<MockTheme>("balanced");
  const [focusMode, setFocusMode] = useState(false);
  const [revealStage, setRevealStage] = useState(4);
  const [revealToken, setRevealToken] = useState(0);

  const reloadHistory = async () => {
    const result = await History();
    setEntries(result as KathaEntry[]);
    if (result.length > 0) {
      setActive((prev) => prev ?? (result[0] as KathaEntry));
    }
  };

  useEffect(() => {
    void reloadHistory();
  }, []);

  useEffect(() => {
    if (!active) return;
    if (revealStage !== 1) return;
    const t1 = window.setTimeout(
      () => setRevealStage((prev) => Math.max(prev, 2)),
      240,
    );
    const t2 = window.setTimeout(
      () => setRevealStage((prev) => Math.max(prev, 3)),
      520,
    );
    const t3 = window.setTimeout(
      () => setRevealStage((prev) => Math.max(prev, 4)),
      840,
    );
    return () => {
      window.clearTimeout(t1);
      window.clearTimeout(t2);
      window.clearTimeout(t3);
    };
  }, [active?.id, revealToken]);

  useEffect(() => {
    if (!focusMode) return;
    setRawOpen(false);
    setPastDrawerOpen(false);
  }, [focusMode]);

  const write = async () => {
    setLoading(true);
    setError("");
    try {
      const fromISO = customFrom ? new Date(customFrom).toISOString() : "";
      const toISO = customTo ? new Date(customTo).toISOString() : "";
      const result = (await WriteKatha(
        preset,
        fromISO,
        toISO,
        mockTheme,
      )) as KathaEntry;
      setRevealStage(1);
      setRevealToken((n) => n + 1);
      setActive(result);
      await reloadHistory();
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  };

  const copyKatha = useCallback(async () => {
    if (!active) return;
    const text = buildKathaMarkdown(active);
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      setError("Could not copy to clipboard.");
    }
  }, [active]);

  const exportMarkdown = useCallback(() => {
    if (!active) return;
    window.alert(
      "Export to file will arrive in a future build. For now, use Copy and paste into your notes app.",
    );
  }, [active]);

  return (
    <AppShell>
      <KathaHeader
        onOpenPastChapters={() => setPastDrawerOpen(true)}
        hidePastChaptersButton={focusMode}
      />
      <Toolbar
        preset={preset}
        onPresetChange={setPreset}
        customFrom={customFrom}
        customTo={customTo}
        onCustomFromChange={setCustomFrom}
        onCustomToChange={setCustomTo}
        mockTheme={mockTheme}
        onMockThemeChange={setMockTheme}
        loading={loading}
        onGenerate={write}
        onRegenerate={write}
        onCopy={copyKatha}
        onExportMarkdown={exportMarkdown}
        onToggleRaw={() => setRawOpen((o) => !o)}
        rawOpen={rawOpen}
        hasActiveChapter={!!active}
        focusMode={focusMode}
        onToggleFocusMode={() => setFocusMode((v) => !v)}
      />

      {error && (
        <motion.div
          initial={{ opacity: 0, y: -6 }}
          animate={{ opacity: 1, y: 0 }}
          role="alert"
          className="mb-6 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800"
        >
          {error}
        </motion.div>
      )}

      <div
        className={`grid gap-10 xl:items-start ${focusMode ? "xl:grid-cols-1" : "xl:grid-cols-[1fr_280px]"}`}
      >
        <motion.div
          layout
          className={`min-w-0 ${focusMode ? "mx-auto max-w-4xl" : "max-w-3xl"}`}
        >
          <AnimatePresence mode="wait">
            {loading ? (
              <motion.div key="loading" {...sceneTransition}>
                <LoadingStoryState />
              </motion.div>
            ) : active ? (
              <motion.div
                key={`${active.id}-${preset}-${revealToken}`}
                initial={{ opacity: 0, x: 8 }}
                animate={{ opacity: 1, x: 0 }}
                exit={{ opacity: 0, x: -8 }}
                transition={{ duration: 0.28 }}
                className="space-y-0"
              >
                <ChapterHero
                  entry={active}
                  revealStage={revealStage}
                  focusMode={focusMode}
                />
                <StorySections
                  entry={active}
                  revealStage={revealStage}
                  focusMode={focusMode}
                />
              </motion.div>
            ) : (
              <motion.div key="empty" {...sceneTransition}>
                <EmptyStoryState onGenerate={write} />
              </motion.div>
            )}
          </AnimatePresence>
        </motion.div>

        <aside className={focusMode ? "hidden" : "hidden xl:block"}>
          <div className="sticky top-6 rounded-2xl border border-parchment-200/90 bg-parchment-50/90 p-4 shadow-paper">
            <PastChapters
              entries={entries}
              active={active}
              onSelect={(entry) => {
                setRevealStage(4);
                setActive(entry);
              }}
            />
          </div>
        </aside>
      </div>

      <PastChaptersDrawer
        open={!focusMode && pastDrawerOpen}
        onClose={() => setPastDrawerOpen(false)}
        entries={entries}
        active={active}
        onSelect={(entry) => {
          setRevealStage(4);
          setActive(entry);
        }}
      />

      <KathaTimelineDrawer
        open={rawOpen}
        onClose={() => setRawOpen(false)}
        entry={active}
      />
    </AppShell>
  );
}

export default App;
