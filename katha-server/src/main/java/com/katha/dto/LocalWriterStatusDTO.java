package com.katha.dto;

import java.util.List;

public record LocalWriterStatusDTO(
        String provider,
        String status,
        String endpoint,
        boolean apiServerReachable,
        String apiServerStatus,
        String apiServerError,
        boolean installed,
        boolean running,
        boolean cliFound,
        String cliPath,
        String cliStatus,
        boolean desktopAppFound,
        String desktopAppPath,
        List<OllamaProcessDTO> runningProcesses,
        boolean modelPresent,
        boolean modelAvailable,
        String modelStatus,
        String modelName,
        List<String> installedModels,
        boolean canGenerate,
        boolean canInstall,
        boolean canStart,
        boolean canPullModel,
        String errorMessage,
        String checkedAt,
        LocalAIDiagnosticsDTO diagnostics) {
}
