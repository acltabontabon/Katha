package com.katha.dto;

public record GenerationStageDiagnosticsDTO(
        String stage,
        String startedAt,
        long durationMs,
        int promptChars,
        int responseStatus,
        String errorType,
        String rawError,
        String parseError,
        boolean retried,
        int retryCount,
        String finalResult,
        Long timeoutMs,
        Integer repoCount,
        String rawModelOutputPreview,
        String extractedJsonPreview,
        String detectedThinkingBlock,
        String detectedMarkdownFence,
        String detectedJsonCandidate) {
}
