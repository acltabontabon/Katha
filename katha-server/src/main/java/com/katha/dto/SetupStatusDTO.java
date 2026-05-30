package com.katha.dto;

import java.util.List;

public record SetupStatusDTO(
        boolean installed,
        boolean running,
        boolean modelAvailable,
        boolean testPassed,
        String testPreview,
        String currentStep,
        String errorMessage,
        String actionableMessage,
        String details,
        String errorCode,
        String progressMessage,
        List<String> suggestedActions,
        boolean canOpenOllama,
        boolean setupCompleted,
        String modelName,
        boolean needsOnboarding,
        boolean isAutoStart,
        boolean localAIReady,
        boolean githubConnected,
        boolean gitlabConnected,
        String selectedDefaultRange,
        String githubUsername,
        String githubAvatarUrl,
        String gitlabUsername,
        String gitlabAvatarUrl,
        int sampleActivityCount,
        int accessibleReposCount,
        long downloadCompleted,
        long downloadTotal,
        String downloadLastStatus) {
}
