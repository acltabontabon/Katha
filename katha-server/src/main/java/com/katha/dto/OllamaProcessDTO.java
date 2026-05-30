package com.katha.dto;

/** A running Ollama process, as surfaced in local-writer diagnostics ({pid, command}). */
public record OllamaProcessDTO(int pid, String command) {
}
