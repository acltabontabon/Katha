package com.katha.dto;

import java.util.List;

public record LocalAIDiagnosticsDTO(
        boolean apiReachable,
        String apiServerStatus,
        String apiEndpoint,
        String apiError,
        boolean desktopAppFound,
        String desktopAppPath,
        boolean cliFound,
        String cliPath,
        String cliStatus,
        List<OllamaProcessDTO> runningProcesses,
        String expectedModel,
        List<String> installedModels,
        boolean modelAvailable,
        String modelStatus,
        String readiness,
        boolean canGenerate,
        boolean canInstall,
        boolean canStart,
        boolean canPullModel,
        String lastCheckAt,
        String platform,
        String appDataPath) {
}
