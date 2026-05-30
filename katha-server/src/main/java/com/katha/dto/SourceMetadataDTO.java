package com.katha.dto;

/** Persisted chapter provenance (non-secret). */
public record SourceMetadataDTO(String provider, String host, String scope) {
}
