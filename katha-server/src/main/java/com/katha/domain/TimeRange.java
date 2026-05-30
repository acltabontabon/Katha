package com.katha.domain;

import java.time.Instant;

/**
 * A chapter's time window. {@code preset} is one of {@code weekly|monthly|ytd|custom} (stored in the
 * {@code chapters.range_type} column); {@code from}/{@code to} are the inclusive bounds.
 */
public record TimeRange(String preset, Instant from, Instant to) {

    public static final String WEEKLY = "weekly";
    public static final String MONTHLY = "monthly";
    public static final String YTD = "ytd";
    public static final String CUSTOM = "custom";
}
