type Props = {
  preview?: string;
};

export function TestKathaPreview({ preview }: Props) {
  return (
    <div className="rounded-2xl border border-parchment-200 bg-parchment-50 px-3 py-2">
      <p className="text-xs text-ink-500">Test output</p>
      <p className="mt-1 text-sm italic text-ink-700">
        {preview?.trim() ||
          "Your local writer responded, but the sample was empty. You can run the test again."}
      </p>
    </div>
  );
}
