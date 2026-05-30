package com.katha.dto;

public record GitLabVerificationDTO(
        boolean connected,
        String host,
        String username,
        String avatarUrl,
        int sampleActivityCount,
        int accessibleProjectsCount,
        String errorMessage,
        String details) {
}
