package com.katha.dto;

public record GenerationDTO(
        String provider,
        String modelName,
        String tone,
        GenerationDiagnosticsDTO diagnostics) {
}
