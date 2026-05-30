package com.katha.source;

/** A user-facing source-provider error with a machine code and optional developer detail. */
public class SourceException extends RuntimeException {

    public enum Code {
        BAD_CREDENTIALS,
        RATE_LIMITED,
        NO_ACTIVITY,
        NETWORK_ERROR,
        UNKNOWN
    }

    private final Code code;
    private final String details;

    public SourceException(Code code, String message) {
        this(code, message, null);
    }

    public SourceException(Code code, String message, String details) {
        super(message);
        this.code = code;
        this.details = details;
    }

    public Code code() {
        return code;
    }

    public String details() {
        return details == null ? "" : details;
    }
}
