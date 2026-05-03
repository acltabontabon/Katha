import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import { GetSourceProviderState } from "../../../wailsjs/go/app/App";
import type {
  GitHubVerificationResult,
  GitLabVerificationResult,
  SetupStatus,
  SourceProviderState,
} from "../../types";

export type SourceProviderChoice = "github" | "gitlab";

type Props = {
  status: SetupStatus | null;
  tokenInput: string;
  onTokenInput: (v: string) => void;
  onVerifyGitHub: (token: string) => void;
  githubVerification: GitHubVerificationResult | null;
  githubVerifying: boolean;
  gitlabVerification: GitLabVerificationResult | null;
  gitlabVerifying: boolean;
  onVerifyGitLab: (args: {
    host: string;
    token: string;
    scope: string;
    groupPath: string;
    projectPaths: string;
    includeArchived: boolean;
    includeMergeRequests: boolean;
    includeIssues: boolean;
    commitEmailAliases: string;
  }) => void;
  showTokenHint: boolean;
  onShowTokenHint: () => void;
  onOpenHelpModal: () => void;
  /** When a token is already stored, show an explicit Unlink control. */
  onUnlinkGitHub?: () => void | Promise<void>;
  onUnlinkGitLab?: () => void | Promise<void>;
};

export function ConnectSourcePanel({
  status,
  tokenInput,
  onTokenInput,
  onVerifyGitHub,
  githubVerification,
  githubVerifying,
  gitlabVerification,
  gitlabVerifying,
  onVerifyGitLab,
  showTokenHint,
  onShowTokenHint,
  onOpenHelpModal,
  onUnlinkGitHub,
  onUnlinkGitLab,
}: Props) {
  const [provider, setProvider] = useState<SourceProviderChoice>("github");
  const [glHost, setGlHost] = useState("https://gitlab.com");
  const [glToken, setGlToken] = useState("");
  const [glCommitEmails, setGlCommitEmails] = useState("");

  useEffect(() => {
    if (gitlabVerification?.connected && gitlabVerification.host) {
      setGlHost((prev) =>
        prev.trim() === "" || prev === "https://gitlab.com"
          ? `https://${gitlabVerification.host.replace(/^https?:\/\//, "")}`
          : prev,
      );
    }
  }, [gitlabVerification?.connected, gitlabVerification?.host]);

  useEffect(() => {
    if (provider !== "gitlab") {
      return;
    }
    let cancelled = false;
    void (async () => {
      try {
        const sp = (await GetSourceProviderState()) as unknown as SourceProviderState;
        if (cancelled) return;
        const saved = typeof sp.gitlabCommitEmailAliases === "string" ? sp.gitlabCommitEmailAliases : "";
        if (saved.trim()) {
          setGlCommitEmails(saved);
        }
      } catch {
        /* ignore */
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [provider, gitlabVerification?.connected]);

  const tokenLabelClass = "block text-xs font-medium text-ink-600";
  const tokenInputClass =
    "mt-[10px] w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none";

  return (
    <>
      <div className="rounded-2xl border border-parchment-200/80 bg-parchment-50/80 px-4 py-3 text-sm text-ink-700">
        <p className="font-medium text-ink-900">Choose your source</p>
        <div className="mt-3 flex flex-wrap gap-3">
          <label className="flex cursor-pointer items-center gap-2 text-sm">
            <input
              type="radio"
              name="src-provider"
              checked={provider === "github"}
              onChange={() => setProvider("github")}
              className="accent-accent-600"
            />
            GitHub
          </label>
          <label className="flex cursor-pointer items-center gap-2 text-sm">
            <input
              type="radio"
              name="src-provider"
              checked={provider === "gitlab"}
              onChange={() => setProvider("gitlab")}
              className="accent-accent-600"
            />
            GitLab
          </label>
        </div>
      </div>

      {provider === "github" ? (
        <div className="mt-6 min-w-0">
          {status?.githubConnected && onUnlinkGitHub ? (
            <div className="mb-4 flex flex-col gap-3 rounded-2xl border border-parchment-200/80 bg-parchment-50/90 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
              <p className="text-xs leading-snug text-ink-600">
                A GitHub token is saved on this Mac. Unlink it if you want to use a different account or
                revoke access.
              </p>
              <button
                type="button"
                onClick={() => void onUnlinkGitHub()}
                className="shrink-0 rounded-2xl border border-parchment-300 bg-white px-4 py-2 text-sm font-semibold text-ink-800 shadow-sm transition-colors hover:bg-parchment-50"
              >
                Unlink GitHub
              </button>
            </div>
          ) : null}
          {githubVerification?.connected ? (
            <motion.div
              initial={{ opacity: 0, scale: 0.98 }}
              animate={{ opacity: 1, scale: 1 }}
              className="rounded-2xl border border-emerald-200 bg-emerald-50/80 p-4"
            >
              <p className="text-sm font-semibold text-emerald-900">
                @{githubVerification.username || status?.githubUsername || "github-user"}
              </p>
              <p className="mt-1 text-xs text-emerald-800">
                Sample activity:{" "}
                {githubVerification.sampleActivityCount ?? status?.sampleActivityCount ?? 0}
              </p>
              {githubVerification.errorMessage ? (
                <p className="mt-2 text-xs text-amber-700">{githubVerification.errorMessage}</p>
              ) : null}
            </motion.div>
          ) : null}
          <div className={`min-w-0 ${githubVerification?.connected ? "mt-4" : ""}`}>
            <div className="flex flex-wrap items-baseline gap-x-1 text-xs leading-normal">
              <label htmlFor="connect-github-token" className="font-medium text-ink-600">
                GitHub Token
              </label>
              <span className="text-ink-500">(</span>
              <button
                type="button"
                onClick={onOpenHelpModal}
                className="font-medium text-accent-700 underline-offset-2 hover:underline"
              >
                Show steps
              </button>
              <span className="text-ink-500">)</span>
            </div>
            <input
              id="connect-github-token"
              type="password"
              value={tokenInput}
              onChange={(event) => onTokenInput(event.target.value)}
              placeholder="ghp_... or github_pat_..."
              className={tokenInputClass}
            />
          </div>
          <div className="mt-[22px]">
            <button
              type="button"
              onClick={() => {
                if (tokenInput.trim().length === 0) {
                  onShowTokenHint();
                  return;
                }
                onVerifyGitHub(tokenInput);
              }}
              disabled={githubVerifying}
              className="inline-flex items-center rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-60"
            >
              {githubVerifying ? "Reading your GitHub activity..." : "Verify GitHub"}
            </button>
          </div>
          {!githubVerifying &&
          githubVerification &&
          !githubVerification.connected &&
          githubVerification.errorMessage?.trim() ? (
            <p
              className="mt-3 rounded-xl border border-rose-200/70 bg-rose-50/80 px-3 py-2 text-sm leading-relaxed text-rose-900/95"
              role="alert"
            >
              {githubVerification.errorMessage}
            </p>
          ) : null}
          {showTokenHint && tokenInput.trim().length === 0 ? (
            <p className="mt-2 text-xs text-amber-700">Paste your GitHub token to continue.</p>
          ) : null}
        </div>
      ) : (
        <div className="mt-6 min-w-0">
          {status?.gitlabConnected && onUnlinkGitLab ? (
            <div className="mb-4 flex flex-col gap-3 rounded-2xl border border-parchment-200/80 bg-parchment-50/90 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
              <p className="text-xs leading-snug text-ink-600">
                A GitLab token is saved on this Mac. Unlink it if you want to use a different host or
                account.
              </p>
              <button
                type="button"
                onClick={() => void onUnlinkGitLab()}
                className="shrink-0 rounded-2xl border border-parchment-300 bg-white px-4 py-2 text-sm font-semibold text-ink-800 shadow-sm transition-colors hover:bg-parchment-50"
              >
                Unlink GitLab
              </button>
            </div>
          ) : null}
          {gitlabVerification?.connected ? (
            <motion.div
              initial={{ opacity: 0, scale: 0.98 }}
              animate={{ opacity: 1, scale: 1 }}
              className="rounded-2xl border border-emerald-200 bg-emerald-50/80 p-4"
            >
              <p className="text-sm font-semibold text-emerald-900">
                @{gitlabVerification.username || status?.gitlabUsername || "gitlab-user"} ·{" "}
                {gitlabVerification.host}
              </p>
              <p className="mt-1 text-xs text-emerald-800">
                Sample activity: {gitlabVerification.sampleActivityCount ?? 0} · Accessible projects:{" "}
                {gitlabVerification.accessibleProjectsCount ?? 0}
              </p>
              {gitlabVerification.errorMessage ? (
                <p className="mt-2 text-xs text-amber-700">{gitlabVerification.errorMessage}</p>
              ) : null}
            </motion.div>
          ) : null}

          <label className={`${tokenLabelClass} ${gitlabVerification?.connected ? "mt-4" : ""}`}>
            GitLab host
            <input
              type="text"
              value={glHost}
              onChange={(e) => setGlHost(e.target.value)}
              placeholder="https://gitlab.com or https://gitlab.company.com"
              className={tokenInputClass}
            />
          </label>

          <div className="mt-4 min-w-0">
            <div className="flex flex-wrap items-baseline gap-x-1 text-xs leading-normal">
              <label htmlFor="connect-gitlab-token" className="font-medium text-ink-600">
                GitLab Token
              </label>
              <span className="text-ink-500">(</span>
              <button
                type="button"
                onClick={onOpenHelpModal}
                className="font-medium text-accent-700 underline-offset-2 hover:underline"
              >
                Show steps
              </button>
              <span className="text-ink-500">)</span>
            </div>
            <input
              id="connect-gitlab-token"
              type="password"
              value={glToken}
              onChange={(e) => setGlToken(e.target.value)}
              placeholder="glpat_..."
              className={tokenInputClass}
            />
          </div>

          <label className="mt-4 block text-xs font-medium text-ink-600">
            Additional commit emails
            <textarea
              value={glCommitEmails}
              onChange={(e) => setGlCommitEmails(e.target.value)}
              placeholder={"you@company.com\nalias@other.org"}
              rows={3}
              className={tokenInputClass}
            />
          </label>

          <div className="mt-[22px]">
            <button
              type="button"
              onClick={() => {
                if (!glToken.trim()) {
                  onShowTokenHint();
                  return;
                }
                onVerifyGitLab({
                  host: glHost.trim() || "https://gitlab.com",
                  token: glToken.trim(),
                  scope: "user",
                  groupPath: "",
                  projectPaths: "",
                  includeArchived: false,
                  includeMergeRequests: true,
                  includeIssues: true,
                  commitEmailAliases: glCommitEmails,
                });
              }}
              disabled={gitlabVerifying}
              className="inline-flex items-center rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-60"
            >
              {gitlabVerifying ? "Verifying GitLab..." : "Verify GitLab"}
            </button>
          </div>
          {!gitlabVerifying &&
          gitlabVerification &&
          !gitlabVerification.connected &&
          gitlabVerification.errorMessage?.trim() ? (
            <p
              className="mt-3 rounded-xl border border-rose-200/70 bg-rose-50/80 px-3 py-2 text-sm leading-relaxed text-rose-900/95"
              role="alert"
            >
              {gitlabVerification.errorMessage}
            </p>
          ) : null}
          {showTokenHint && provider === "gitlab" && !glToken.trim() ? (
            <p className="mt-2 text-xs text-amber-700">Paste your GitLab token to continue.</p>
          ) : null}
        </div>
      )}
    </>
  );
}
