package com.katha.dto;

public record StartupContextDTO(
        boolean setupCompleted,
        boolean githubConnected,
        boolean gitlabConnected,
        String activeSourceProvider,
        String githubUsername,
        String githubAvatarUrl,
        String gitlabUsername,
        String gitlabAvatarUrl,
        String gitlabHost,
        String selectedDefaultRange,
        String modelName,
        String ollamaEndpoint,
        boolean lastKnownLocalAIReady,
        String lastLocalAIReadyAt,
        boolean hasSavedChapters) {
}
