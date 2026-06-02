package com.katha.dto;

import java.util.List;

public record GenerationDiagnosticsDTO(
        String provider,
        String modelName,
        String endpoint,
        String startedAt,
        long durationMs,
        int activityCount,
        int repoCount,
        int selectedCommits,
        int promptChars,
        int responseStatus,
        String errorType,
        String rawError,
        String parseError,
        boolean retried,
        int retryCount,
        String finalResult,
        String failedStage,
        List<GenerationStageDiagnosticsDTO> stages,
        String validationResult,
        List<String> validationReasons,
        boolean unloadAttempted,
        String unloadResult,
        String unloadError,
        Integer phraseHopsUsed,
        Integer fieldRepairsApplied,
        Integer compressedThemeCount,
        Integer finalPromptMaterialCount,
        Boolean repairAttempted,
        Boolean repairSucceeded,
        Boolean contentRepairAttempted,
        List<String> contentRepairFields,
        List<String> validationReasonsBeforeRepair,
        List<String> validationReasonsAfterRepair,
        List<String> optionalFieldsDropped,
        List<String> deterministicFieldsAdjusted,
        List<String> validationWarnings,
        String contentRepairSucceeded,
        Boolean similarityIgnoredDueToOverlap,
        Double rangeOverlapMax,
        Double materialOverlapMax,
        List<String> similarityWarnings,
        GenerationStageDiagnosticsDTO stage1,
        GenerationStageDiagnosticsDTO jsonRepair) {

    /** Builds a diagnostics record from the commonly-set fields, leaving optional metadata null. */
    public static GenerationDiagnosticsDTO core(String provider, String modelName, String endpoint, String startedAt,
            long durationMs, int activityCount, int repoCount, int promptChars, int retryCount,
            String finalResult, List<GenerationStageDiagnosticsDTO> stages, GenerationStageDiagnosticsDTO stage1,
            Boolean repairAttempted) {
        return new GenerationDiagnosticsDTO(provider, modelName, endpoint, startedAt, durationMs, activityCount,
                repoCount, 0, promptChars, 200, "", "", "", retryCount > 0, retryCount, finalResult, "", stages,
                "ok", null, false, "", null, null, null, null, null, repairAttempted, repairAttempted, null,
                null, null, null, null, null, null, null, null, null, null, null, stage1, null);
    }

    /** Returns a copy with the content-repair metadata populated. */
    public GenerationDiagnosticsDTO withContentRepair(boolean attempted, List<String> fields,
            List<String> before, List<String> after, List<String> dropped) {
        return new GenerationDiagnosticsDTO(provider, modelName, endpoint, startedAt, durationMs, activityCount,
                repoCount, selectedCommits, promptChars, responseStatus, errorType, rawError, parseError, retried,
                retryCount, finalResult, failedStage, stages, validationResult, validationReasons, unloadAttempted,
                unloadResult, unloadError, phraseHopsUsed, fieldRepairsApplied, compressedThemeCount,
                finalPromptMaterialCount, repairAttempted, repairSucceeded, attempted ? Boolean.TRUE : contentRepairAttempted,
                emptyToNull(fields), emptyToNull(before), emptyToNull(after), emptyToNull(dropped),
                deterministicFieldsAdjusted, validationWarnings, contentRepairSucceeded, similarityIgnoredDueToOverlap,
                rangeOverlapMax, materialOverlapMax, similarityWarnings, stage1, jsonRepair);
    }

    private static List<String> emptyToNull(List<String> l) {
        return l == null || l.isEmpty() ? null : l;
    }
}
