import { AlertCircle } from "lucide-react";

type Props = {
  title: string;
  suggestions: string[];
  details?: string;
  showDetails: boolean;
  onToggleDetails: () => void;
};

export function SetupErrorPanel({
  title,
  suggestions,
  details,
  showDetails,
  onToggleDetails,
}: Props) {
  return (
    <div className="rounded-2xl border border-rose-200 bg-rose-50/90 p-4">
      <div className="flex items-start gap-3">
        <AlertCircle className="mt-0.5 h-5 w-5 text-rose-600" />
        <div className="space-y-2">
          <p className="text-sm font-semibold text-rose-700">{title}</p>
          {suggestions.length > 0 && (
            <ul className="list-disc space-y-1 pl-4 text-xs text-rose-700/90">
              {suggestions.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          )}
          {details ? (
            <button
              type="button"
              onClick={onToggleDetails}
              className="text-xs font-medium text-rose-700 underline underline-offset-2"
            >
              {showDetails ? "Hide details" : "Show details"}
            </button>
          ) : null}
          {showDetails && details ? (
            <pre className="max-h-32 overflow-auto rounded-xl border border-rose-200 bg-rose-100/80 p-2 text-xs text-rose-800">
              {details}
            </pre>
          ) : null}
        </div>
      </div>
    </div>
  );
}
