package com.katha.source;

/** Result of verifying a source token (non-secret metadata). */
public record ConnectionStatus(
        boolean ok,
        String message,
        String username,
        String avatarUrl,
        int accessibleCount,
        String details) {

    public static ConnectionStatus fail(String message) {
        return new ConnectionStatus(false, message, "", "", 0, "");
    }
}
