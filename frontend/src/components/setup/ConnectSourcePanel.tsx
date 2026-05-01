import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import { GetSourceProviderState } from "../../../wailsjs/go/main/App";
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
  onSkipSource: () => void;
  onOpenGitHubTokenSettings: () => void;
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
  onOpenGitLabTokenSettings: (host: string) => void;
  showTokenHint: boolean;
  onShowTokenHint: () => void;
  onOpenHelpModal: () => void;
};

export function ConnectSourcePanel({
  status,
  tokenInput,
  onTokenInput,
  onVerifyGitHub,
  onSkipSource,
  onOpenGitHubTokenSettings,
  githubVerification,
  githubVerifying,
  gitlabVerification,
  gitlabVerifying,
  onVerifyGitLab,
  onOpenGitLabTokenSettings,
  showTokenHint,
  onShowTokenHint,
  onOpenHelpModal,
}: Props) {
  const [provider, setProvider] = useState<SourceProviderChoice>("github");
  const [glHost, setGlHost] = useState("https://gitlab.com");
  const [glToken, setGlToken] = useState("");
  const [glScope, setGlScope] = useState<"user" | "group" | "projects">("user");
  const [glGroup, setGlGroup] = useState("");
  const [glProjects, setGlProjects] = useState("");
  const [glArchived, setGlArchived] = useState(false);
  const [glMRs, setGlMRs] = useState(true);
  const [glIssues, setGlIssues] = useState(true);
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

      {status?.localAIReady ? (
        <div className="rounded-2xl border border-emerald-200/80 bg-emerald-50/85 px-4 py-3 text-sm text-emerald-950">
          <p className="font-medium">Your local writer is ready.</p>
          <p className="mt-1 text-xs text-emerald-900/90">
            Next, connect GitHub or GitLab so Katha can read your activity. Your token stays on this
            device.
          </p>
        </div>
      ) : null}

      {provider === "github" ? (
        <>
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
          <label className="block text-xs font-medium uppercase tracking-wide text-ink-500">
            GitHub token
            <input
              type="password"
              value={tokenInput}
              onChange={(event) => onTokenInput(event.target.value)}
              placeholder="ghp_... or github_pat_..."
              className="mt-2 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none"
            />
          </label>
          <p className="mt-2 text-xs text-ink-500">
            Fine-grained token with read-only repository access is recommended.
          </p>
          <div className="mt-5">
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
          {showTokenHint && tokenInput.trim().length === 0 ? (
            <p className="mt-2 text-xs text-amber-700">Paste your GitHub token to continue.</p>
          ) : null}
        </>
      ) : (
        <>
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

          <label className="block text-xs font-medium uppercase tracking-wide text-ink-500">
            GitLab host
            <input
              type="text"
              value={glHost}
              onChange={(e) => setGlHost(e.target.value)}
              placeholder="https://gitlab.com or https://gitlab.company.com"
              className="mt-2 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none"
            />
          </label>

          <label className="mt-4 block text-xs font-medium uppercase tracking-wide text-ink-500">
            Personal access token
            <input
              type="password"
              value={glToken}
              onChange={(e) => setGlToken(e.target.value)}
              placeholder="glpat-..."
              className="mt-2 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none"
            />
          </label>
          <p className="mt-2 text-xs text-ink-500">
            Your token and chapters stay on this device. Katha only reads activity; it does not write
            to GitLab. Suggested scopes: <code className="rounded bg-parchment-100 px-1">read_api</code>,{" "}
            <code className="rounded bg-parchment-100 px-1">read_repository</code>.
          </p>
          <p className="mt-2 text-xs text-ink-500/90">
            Katha only writes about activity tied to your GitLab identity.
          </p>

          <fieldset className="mt-4 space-y-2">
            <legend className="text-xs font-medium uppercase tracking-wide text-ink-500">
              Scope
            </legend>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="radio"
                name="gl-scope"
                checked={glScope === "user"}
                onChange={() => setGlScope("user")}
                className="accent-accent-600"
              />
              My projects (membership)
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="radio"
                name="gl-scope"
                checked={glScope === "group"}
                onChange={() => setGlScope("group")}
                className="accent-accent-600"
              />
              Group
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="radio"
                name="gl-scope"
                checked={glScope === "projects"}
                onChange={() => setGlScope("projects")}
                className="accent-accent-600"
              />
              Specific projects
            </label>
          </fieldset>

          {glScope === "group" ? (
            <label className="mt-3 block text-xs font-medium uppercase tracking-wide text-ink-500">
              Group path
              <input
                type="text"
                value={glGroup}
                onChange={(e) => setGlGroup(e.target.value)}
                placeholder="e.g. my-team/platform"
                className="mt-2 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none"
              />
            </label>
          ) : null}

          {glScope === "projects" ? (
            <label className="mt-3 block text-xs font-medium uppercase tracking-wide text-ink-500">
              Project paths (one per line)
              <textarea
                value={glProjects}
                onChange={(e) => setGlProjects(e.target.value)}
                placeholder={"group/subgroup/project\nanother/group/proj"}
                rows={4}
                className="mt-2 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none"
              />
            </label>
          ) : null}

          <label className="mt-4 block text-xs font-medium uppercase tracking-wide text-ink-500">
            Additional commit emails
            <textarea
              value={glCommitEmails}
              onChange={(e) => setGlCommitEmails(e.target.value)}
              placeholder={"you@company.com\nalias@other.org"}
              rows={3}
              className="mt-2 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none"
            />
            <span className="mt-1 block font-normal normal-case tracking-normal text-ink-500/85">
              Use this if your Git commits use a different company email. One address per line.
            </span>
          </label>

          <div className="mt-4 space-y-2 rounded-2xl border border-parchment-200/80 bg-white/60 px-3 py-3 text-sm">
            <label className="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                checked={glArchived}
                onChange={(e) => setGlArchived(e.target.checked)}
                className="accent-accent-600"
              />
              Include archived projects
            </label>
            <label className="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                checked={glMRs}
                onChange={(e) => setGlMRs(e.target.checked)}
                className="accent-accent-600"
              />
              Include merge requests
            </label>
            <label className="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                checked={glIssues}
                onChange={(e) => setGlIssues(e.target.checked)}
                className="accent-accent-600"
              />
              Include issues
            </label>
          </div>

          <div className="mt-5 flex flex-wrap gap-2">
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
                  scope: glScope,
                  groupPath: glGroup.trim(),
                  projectPaths: glProjects,
                  includeArchived: glArchived,
                  includeMergeRequests: glMRs,
                  includeIssues: glIssues,
                  commitEmailAliases: glCommitEmails,
                });
              }}
              disabled={gitlabVerifying}
              className="inline-flex items-center rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-60"
            >
              {gitlabVerifying ? "Verifying GitLab..." : "Verify GitLab"}
            </button>
            <button
              type="button"
              onClick={() => onOpenGitLabTokenSettings(glHost)}
              className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700"
            >
              Open token page
            </button>
          </div>
          {showTokenHint && provider === "gitlab" && !glToken.trim() ? (
            <p className="mt-2 text-xs text-amber-700">Paste your GitLab token to continue.</p>
          ) : null}
        </>
      )}

      <div className="mt-3">
        <button
          type="button"
          onClick={onSkipSource}
          disabled={githubVerifying || gitlabVerifying}
          className="text-sm font-medium text-ink-500 underline-offset-2 hover:text-ink-700 hover:underline disabled:opacity-60"
        >
          Skip for now
        </button>
      </div>
      <div className="mt-4 flex flex-wrap items-center gap-x-3 gap-y-1">
        <p className="text-xs text-ink-500">
          Need help creating a token?{" "}
          <button
            type="button"
            onClick={onOpenHelpModal}
            className="font-medium text-accent-700 underline-offset-2 hover:underline"
          >
            Show steps
          </button>
        </p>
        {provider === "github" ? (
          <button
            type="button"
            onClick={onOpenGitHubTokenSettings}
            className="text-xs font-medium text-accent-700 underline-offset-2 hover:underline"
          >
            Open GitHub token page
          </button>
        ) : null}
      </div>
    </>
  );
}
