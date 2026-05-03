import { format, isValid, parseISO } from "date-fns";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { DeleteAllChapters, DeleteChapter, RecentChapters } from "../../../wailsjs/go/app/App";
import type { ChapterSummary } from "../../types";

function rangeLabelFromSummary(s: ChapterSummary): string {
  const from = parseISO(s.rangeStart);
  const to = parseISO(s.rangeEnd);
  if (!isValid(from) || !isValid(to)) return "";
  return `${format(from, "MMM d")} – ${format(to, "MMM d, yyyy")}`;
}

function mapRecentRows(raw: unknown): ChapterSummary[] {
  return (raw as unknown[]).map((r) => {
    const x = (r ?? {}) as Record<string, unknown>;
    return {
      id: String(x.id ?? ""),
      title: String(x.title ?? ""),
      rangeType: String(x.rangeType ?? ""),
      rangeStart: String(x.rangeStart ?? ""),
      rangeEnd: String(x.rangeEnd ?? ""),
      createdAt: String(x.createdAt ?? ""),
    };
  });
}

const PAGE_SIZE = 60;

type Props = {
  visible: boolean;
  activeChapterId: string | null;
  onSelectChapter: (id: string) => void;
  onArchiveChanged: () => void;
};

export function SettingsArchivePanel({
  visible,
  activeChapterId,
  onSelectChapter,
  onArchiveChanged,
}: Props) {
  const [rows, setRows] = useState<ChapterSummary[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [deleteBusyId, setDeleteBusyId] = useState<string | null>(null);
  const [chapterPendingDelete, setChapterPendingDelete] = useState<ChapterSummary | null>(null);
  const [deleteAllOpen, setDeleteAllOpen] = useState(false);
  const [deleteAllPhrase, setDeleteAllPhrase] = useState("");
  const [deleteAllBusy, setDeleteAllBusy] = useState(false);
  const [page, setPage] = useState(1);
  const listScrollRef = useRef<HTMLDivElement>(null);

  const loadRows = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const raw = await RecentChapters(500);
      setRows(mapRecentRows(raw));
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!visible) return;
    void loadRows();
  }, [visible, loadRows]);

  const q = searchQuery.trim().toLowerCase();
  const filtered = useMemo(
    () =>
      !q
        ? rows
        : rows.filter((s) => {
            const range = rangeLabelFromSummary(s).toLowerCase();
            return (
              s.title.toLowerCase().includes(q) ||
              s.id.toLowerCase().includes(q) ||
              range.includes(q)
            );
          }),
    [q, rows],
  );

  const totalPages = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE));

  useEffect(() => {
    setPage(1);
  }, [q, rows.length]);

  useEffect(() => {
    if (page > totalPages) setPage(totalPages);
  }, [page, totalPages]);

  useEffect(() => {
    const el = listScrollRef.current;
    if (el) el.scrollTop = 0;
  }, [page, q]);

  const pageSlice = useMemo(() => {
    const start = (page - 1) * PAGE_SIZE;
    return filtered.slice(start, start + PAGE_SIZE);
  }, [filtered, page]);

  const rangeLabel =
    filtered.length === 0
      ? ""
      : `${(page - 1) * PAGE_SIZE + 1}–${Math.min(page * PAGE_SIZE, filtered.length)}`;

  const confirmDeleteOne = async () => {
    const s = chapterPendingDelete;
    if (!s) return;
    setDeleteBusyId(s.id);
    setError("");
    try {
      await DeleteChapter(s.id);
      setChapterPendingDelete(null);
      await loadRows();
      await onArchiveChanged();
    } catch (e) {
      setError(`${e}`);
    } finally {
      setDeleteBusyId(null);
    }
  };

  const handleDeleteAll = async () => {
    if (deleteAllPhrase.trim() !== "DELETE") return;
    setDeleteAllBusy(true);
    setError("");
    try {
      await DeleteAllChapters();
      setDeleteAllOpen(false);
      setDeleteAllPhrase("");
      await loadRows();
      await onArchiveChanged();
    } catch (e) {
      setError(`${e}`);
    } finally {
      setDeleteAllBusy(false);
    }
  };

  if (!visible) return null;

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 text-sm text-ink-700">
      <div className="shrink-0 rounded-2xl border border-parchment-200 bg-white px-4 py-3 shadow-sm">
        <p className="font-medium text-ink-900">Archive</p>
        <p className="mt-1 text-xs text-ink-500">
          Search and remove saved chapters on this Mac. Showing up to 500 most recent. This does not change your
          GitHub or GitLab activity.
        </p>
        <label className="mt-3 block text-xs font-medium text-ink-600" htmlFor="settings-archive-search">
          Search
        </label>
        <input
          id="settings-archive-search"
          type="search"
          autoComplete="off"
          placeholder="Title, id, or dates…"
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="mt-1 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-800 placeholder:text-ink-400 focus:border-accent-400 focus:outline-none"
        />
      </div>

      {error ? (
        <p
          className="shrink-0 rounded-xl border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800"
          role="alert"
        >
          {error}
        </p>
      ) : null}

      <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl border border-parchment-200 bg-white shadow-sm">
        <div ref={listScrollRef} className="min-h-0 flex-1 overflow-y-auto px-2 py-2">
          {loading ? (
            <p className="px-2 py-6 text-center text-xs text-ink-500">Loading chapters…</p>
          ) : filtered.length === 0 ? (
            <p className="px-2 py-6 text-center text-xs text-ink-500">
              {rows.length === 0 ? "No saved chapters yet." : "No chapters match your search."}
            </p>
          ) : (
            <ul className="divide-y divide-parchment-100">
              {pageSlice.map((s) => {
                const range = rangeLabelFromSummary(s);
                const isActive = activeChapterId && s.id === activeChapterId;
                return (
                  <li
                    key={s.id}
                    className={`flex flex-col gap-2 px-2 py-3 sm:flex-row sm:items-center sm:justify-between ${isActive ? "bg-accent-50/40" : ""}`}
                  >
                    <button
                      type="button"
                      className="min-w-0 flex-1 text-left"
                      onClick={() => onSelectChapter(s.id)}
                    >
                      <p className="truncate font-medium text-ink-900">{s.title || "Untitled chapter"}</p>
                      {range ? <p className="mt-0.5 text-xs text-ink-500">{range}</p> : null}
                      <p className="mt-0.5 truncate font-mono text-[10px] text-ink-400">{s.id}</p>
                    </button>
                    <div className="flex shrink-0 flex-wrap items-center gap-2">
                      <button
                        type="button"
                        onClick={() => onSelectChapter(s.id)}
                        className="rounded-lg border border-parchment-200 bg-white px-2.5 py-1 text-xs font-semibold text-ink-800 hover:bg-parchment-50"
                      >
                        Open
                      </button>
                      <button
                        type="button"
                        disabled={deleteBusyId !== null}
                        onClick={(e) => {
                          e.stopPropagation();
                          setChapterPendingDelete(s);
                        }}
                        className="rounded-lg border border-rose-200 bg-white px-2.5 py-1 text-xs font-semibold text-rose-800 hover:bg-rose-50 disabled:opacity-50"
                      >
                        {deleteBusyId === s.id ? "Removing…" : "Remove"}
                      </button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
        {!loading && filtered.length > PAGE_SIZE ? (
          <div className="flex shrink-0 flex-wrap items-center justify-between gap-2 border-t border-parchment-100 bg-parchment-50/80 px-3 py-2">
            <p className="text-xs text-ink-500">
              Showing {rangeLabel} of {filtered.length}
            </p>
            <div className="flex items-center gap-1">
              <button
                type="button"
                disabled={page <= 1}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                className="rounded-lg border border-parchment-200 bg-white px-2.5 py-1 text-xs font-semibold text-ink-800 disabled:opacity-40"
              >
                Previous
              </button>
              <span className="px-1 text-xs tabular-nums text-ink-500">
                {page} / {totalPages}
              </span>
              <button
                type="button"
                disabled={page >= totalPages}
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                className="rounded-lg border border-parchment-200 bg-white px-2.5 py-1 text-xs font-semibold text-ink-800 disabled:opacity-40"
              >
                Next
              </button>
            </div>
          </div>
        ) : null}
      </div>

      {rows.length > 0 ? (
        <div className="shrink-0 border-t border-parchment-200 pt-2">
          <button
            type="button"
            className="text-xs font-medium text-rose-700 underline-offset-2 hover:underline"
            onClick={() => {
              setDeleteAllPhrase("");
              setDeleteAllOpen(true);
            }}
          >
            Remove all saved chapters from this Mac…
          </button>
        </div>
      ) : null}

      {chapterPendingDelete ? (
        <div
          className="fixed inset-0 z-[220] flex items-center justify-center bg-ink-900/50 p-4"
          role="presentation"
          onClick={() => !deleteBusyId && setChapterPendingDelete(null)}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="archive-delete-one-title"
            className="w-full max-w-md rounded-2xl border border-parchment-200 bg-white p-5 text-sm text-ink-700 shadow-xl"
            onClick={(e) => e.stopPropagation()}
          >
            <p id="archive-delete-one-title" className="font-semibold text-ink-900">
              Remove this chapter?
            </p>
            <p className="mt-2 text-xs leading-relaxed text-ink-600">
              <span className="font-medium text-ink-800">
                “{chapterPendingDelete.title || "Untitled"}”
              </span>{" "}
              will be permanently removed from this Mac. This cannot be undone.
            </p>
            <div className="mt-4 flex flex-wrap justify-end gap-2">
              <button
                type="button"
                disabled={deleteBusyId !== null}
                className="rounded-xl border border-parchment-200 bg-white px-3 py-1.5 text-xs font-semibold text-ink-800 disabled:opacity-50"
                onClick={() => !deleteBusyId && setChapterPendingDelete(null)}
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={deleteBusyId !== null}
                className="rounded-xl bg-rose-700 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                onClick={() => void confirmDeleteOne()}
              >
                {deleteBusyId === chapterPendingDelete.id ? "Removing…" : "Remove chapter"}
              </button>
            </div>
          </div>
        </div>
      ) : null}

      {deleteAllOpen ? (
        <div
          className="fixed inset-0 z-[220] flex items-center justify-center bg-ink-900/50 p-4"
          role="presentation"
          onClick={() => !deleteAllBusy && setDeleteAllOpen(false)}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="archive-delete-all-title"
            className="max-h-[min(85vh,24rem)] w-full max-w-md overflow-y-auto rounded-2xl border border-parchment-200 bg-white p-5 text-sm text-ink-700 shadow-xl"
            onClick={(e) => e.stopPropagation()}
          >
            <p id="archive-delete-all-title" className="font-semibold text-ink-900">
              Remove every saved chapter?
            </p>
            <p className="mt-2 text-xs leading-relaxed text-ink-600">
              This permanently deletes all Katha chapters stored in the local database on this Mac. Your remote
              repositories are not affected. This cannot be undone.
            </p>
            <label className="mt-4 block text-xs font-medium text-ink-600" htmlFor="archive-delete-all-confirm">
              Type <span className="font-mono font-semibold text-ink-800">DELETE</span> to confirm
            </label>
            <input
              id="archive-delete-all-confirm"
              type="text"
              autoComplete="off"
              value={deleteAllPhrase}
              onChange={(e) => setDeleteAllPhrase(e.target.value)}
              disabled={deleteAllBusy}
              className="mt-1 w-full rounded-xl border border-parchment-200 px-3 py-2 font-mono text-sm focus:border-accent-400 focus:outline-none disabled:opacity-50"
            />
            <div className="mt-4 flex flex-wrap justify-end gap-2">
              <button
                type="button"
                disabled={deleteAllBusy}
                className="rounded-xl border border-parchment-200 bg-white px-3 py-1.5 text-xs font-semibold text-ink-800 disabled:opacity-50"
                onClick={() => {
                  setDeleteAllOpen(false);
                  setDeleteAllPhrase("");
                }}
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={deleteAllBusy || deleteAllPhrase.trim() !== "DELETE"}
                className="rounded-xl bg-rose-700 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                onClick={() => void handleDeleteAll()}
              >
                {deleteAllBusy ? "Removing…" : "Remove all"}
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}
