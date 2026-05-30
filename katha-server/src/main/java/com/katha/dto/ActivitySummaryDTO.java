package com.katha.dto;

import java.util.List;

public record ActivitySummaryDTO(
        int commitCount,
        int pullRequestCount,
        int issueCount,
        int repositoryCount,
        int skippedRepoCount,
        List<String> skippedRepoDetails,
        boolean hasPartialFailures,
        String userMessage,
        String details) {
}
