package com.katha.domain;

import java.time.Duration;
import java.time.Instant;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;
import java.time.temporal.ChronoUnit;
import java.util.Locale;

/**
 * API-facing range strings + human label, and the writing-mode selector. Ports Go's
 * {@code domain.ChapterRangePresentation}, {@code formatChapterRangeDates}, and
 * {@code WritingModeForChapterPrompt}.
 */
public final class RangeFormatting {

    /** Maximum inclusive span for a custom range to use the field_note writing mode. */
    public static final Duration FIELD_NOTE_MAX_SPAN = Duration.ofHours(72);

    private static final DateTimeFormatter DAY_MONTH = DateTimeFormatter.ofPattern("MMM d", Locale.ENGLISH);
    private static final DateTimeFormatter DAY_MONTH_YEAR = DateTimeFormatter.ofPattern("MMM d, yyyy", Locale.ENGLISH);

    private RangeFormatting() {
    }

    /** RFC3339 (seconds precision, UTC) string for a range bound. */
    public static String rfc3339(Instant t) {
        if (t == null) {
            return "";
        }
        return DateTimeFormatter.ISO_INSTANT.format(t.truncatedTo(ChronoUnit.SECONDS));
    }

    public record Presentation(String start, String end, String label) {
    }

    public static Presentation present(TimeRange tr) {
        return new Presentation(rfc3339(tr.from()), rfc3339(tr.to()), label(tr.from(), tr.to()));
    }

    /** e.g. "MAY 24 - MAY 31, 2026", or "MAY 31, 2026" same-day, or full dates when years differ. */
    public static String label(Instant from, Instant to) {
        if (from == null || to == null) {
            return "";
        }
        ZonedDateTime f = from.atZone(ZoneOffset.UTC);
        ZonedDateTime t = to.atZone(ZoneOffset.UTC);
        boolean sameDay = f.getYear() == t.getYear() && f.getMonth() == t.getMonth() && f.getDayOfMonth() == t.getDayOfMonth();
        if (sameDay) {
            return DAY_MONTH_YEAR.format(t).toUpperCase(Locale.ENGLISH);
        }
        if (f.getYear() == t.getYear()) {
            return (DAY_MONTH.format(f) + " - " + DAY_MONTH_YEAR.format(t)).toUpperCase(Locale.ENGLISH);
        }
        return (DAY_MONTH_YEAR.format(f) + " - " + DAY_MONTH_YEAR.format(t)).toUpperCase(Locale.ENGLISH);
    }

    /** Selects tone guidance: field_note | chapter | monthly_arc | year_to_date. */
    public static String writingMode(TimeRange tr) {
        String preset = tr.preset() == null ? "" : tr.preset();
        return switch (preset) {
            case TimeRange.MONTHLY -> "monthly_arc";
            case TimeRange.YTD -> "year_to_date";
            case TimeRange.CUSTOM -> {
                if (tr.from() != null && tr.to() != null
                        && Duration.between(tr.from(), tr.to()).compareTo(FIELD_NOTE_MAX_SPAN) <= 0) {
                    yield "field_note";
                }
                yield "chapter";
            }
            default -> "chapter";
        };
    }
}
