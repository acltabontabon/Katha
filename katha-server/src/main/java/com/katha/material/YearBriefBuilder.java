package com.katha.material;

import com.katha.domain.RawActivity;
import com.katha.domain.TimeRange;
import com.katha.dto.MaterialFragmentDTO;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.TreeSet;
import org.springframework.stereotype.Component;

/**
 * Deterministic compression of year-to-date activity into a "Year Brief" prompt block, prepended to
 * the YTD user prompt. Ports Go {@code internal/yearbrief}: themes from the chapter material's
 * fragments (label/evidence/projects/months/strength), top projects, minor threads, dominant arc.
 * The persisted material is unchanged (the same {@link MaterialBuilder} bucketing).
 */
@Component
public class YearBriefBuilder {

    private static final DateTimeFormatter MONTH = DateTimeFormatter.ofPattern("MMM", Locale.ENGLISH);

    /** Builds the Year Brief prompt block from the already-built material + raw activity. */
    public String promptBlock(List<RawActivity> activities, MaterialBuilder.Result mat, TimeRange range) {
        String rangeLabel = com.katha.domain.RangeFormatting.label(range.from(), range.to());
        List<MaterialFragmentDTO> frags = mat.material().fragments();

        Set<String> mainRepos = new LinkedHashSet<>();
        for (MaterialFragmentDTO f : frags) {
            mainRepos.add(f.source());
        }

        StringBuilder b = new StringBuilder();
        b.append("Year Brief (deterministic compression of the year's activity):\n");
        b.append("Range: ").append(rangeLabel).append("\n");
        b.append("Raw activity scanned: ").append(activities.size()).append("\n");
        b.append("Sources: ").append(mat.source().scannedSources()).append("\n");

        String dominantArc = "";
        if (!frags.isEmpty() && frags.get(0).label() != null && !frags.get(0).label().isBlank()) {
            dominantArc = frags.get(0).label() + " was the strongest thread in this window.";
        }
        if (!dominantArc.isEmpty()) {
            b.append("\nDominant arc:\n").append(dominantArc).append("\n");
        }

        if (!frags.isEmpty()) {
            b.append("\nTop themes (ranked):\n");
            int i = 1;
            for (MaterialFragmentDTO f : frags) {
                List<String> evidence = f.details() == null ? List.of() : f.details();
                if (evidence.size() > 4) {
                    evidence = evidence.subList(0, 4);
                }
                String strength = evidence.isEmpty() ? "low" : (f.details().size() >= 3 ? "high" : "medium");
                b.append(i++).append(". ").append(f.label()).append(" (strength: ").append(strength).append(")\n");
                if (!evidence.isEmpty()) {
                    b.append("   Evidence: ").append(String.join("; ", evidence)).append("\n");
                }
                b.append("   Projects: ").append(f.source()).append("\n");
                List<String> months = monthsActiveForRepo(activities, f.source());
                if (!months.isEmpty()) {
                    b.append("   Months active: ").append(String.join(", ", months)).append("\n");
                }
            }
        }

        if (!frags.isEmpty()) {
            List<String> topProjects = new ArrayList<>();
            for (MaterialFragmentDTO f : frags) {
                topProjects.add(f.source());
            }
            b.append("\nTop projects: ").append(String.join(", ", topProjects)).append("\n");
        }

        List<String> minor = new ArrayList<>();
        Set<String> seenMinor = new LinkedHashSet<>();
        for (RawActivity a : activities) {
            String repo = a.repo() == null ? "" : a.repo().trim();
            if (repo.isEmpty() || mainRepos.contains(repo) || !seenMinor.add(repo)) {
                continue;
            }
            minor.add(repo);
        }
        minor.sort(String::compareTo);
        if (!minor.isEmpty()) {
            b.append("\nMinor threads (do not focus on these): ").append(String.join("; ", minor)).append("\n");
        }

        b.append("\nInstruction: Do not mention every thread. Focus on the strongest 2–4 themes from the brief.\n");
        return b.toString();
    }

    private static List<String> monthsActiveForRepo(List<RawActivity> activities, String repo) {
        Set<String> seen = new TreeSet<>();
        List<String> ordered = new ArrayList<>();
        Set<Integer> keys = new TreeSet<>();
        for (RawActivity a : activities) {
            if (!repo.equals(a.repo() == null ? "" : a.repo().trim()) || a.timestamp() == null) {
                continue;
            }
            ZonedDateTime t = a.timestamp().atZone(ZoneOffset.UTC);
            keys.add(t.getYear() * 100 + t.getMonthValue());
        }
        for (int key : keys) {
            int month = key % 100;
            String label = MONTH.format(ZonedDateTime.of(2000, month, 1, 0, 0, 0, 0, ZoneOffset.UTC))
                    .toUpperCase(Locale.ENGLISH);
            if (seen.add(label)) {
                ordered.add(label);
            }
        }
        return ordered;
    }
}
