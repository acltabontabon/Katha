package com.katha.generation;

/**
 * One generation/setup progress event streamed to the UI over SSE (replaces the Wails
 * {@code katha:generation-progress} event). The terminal {@code stage="complete"} event carries the
 * finished chapter in {@link #data} (a {@code KathaDTO}); intermediate events leave it null.
 */
public record GenerationProgress(
        String stage,
        String label,
        int progress,
        String detail,
        Integer current,
        Integer total,
        Object data) {

    public static GenerationProgress of(String stage, String label, int progress) {
        return new GenerationProgress(stage, label, progress, null, null, null, null);
    }

    public static GenerationProgress of(String stage, String label, int progress, String detail) {
        return new GenerationProgress(stage, label, progress, detail, null, null, null);
    }

    public static GenerationProgress complete(Object data) {
        return new GenerationProgress("complete", "Chapter ready.", 100, null, null, null, data);
    }

    public static GenerationProgress failed(String label, String detail) {
        return new GenerationProgress("failed", label, 0, detail, null, null, null);
    }
}
