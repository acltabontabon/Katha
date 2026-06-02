package com.katha.dto;

public record GitHubVerificationDTO(
        boolean connected,
        String username,
        String avatarUrl,
        int sampleActivityCount,
        int accessibleReposCount,
        String errorMessage,
        String details) {
}
