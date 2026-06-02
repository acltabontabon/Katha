package com.katha.material;

import com.katha.domain.ActivityKind;
import com.katha.domain.RawActivity;
import com.katha.dto.ChapterMaterialDTO;
import com.katha.dto.ChapterSourceDTO;
import com.katha.dto.MaterialFragmentDTO;
import com.katha.dto.MaterialThreadDTO;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.regex.Pattern;
import org.springframework.stereotype.Component;

/**
 * Buckets raw activity into fragment groups + source counts. Ports Go {@code material.builder}:
 * group by repo, score (count + 2·PR + 1·issue), take the top ≤5 repos with score ≥ 2 (else the
 * top repo), and extract 2–4 normalized detail phrases per repo. Normalization inlines the Go
 * activity normalizer's {@code summary = title + ": " + description}.
 */
@Component
public class MaterialBuilder {

    private static final Pattern COMMIT_TYPE_PREFIX = Pattern.compile(
            "(?i)^(?:feat|fix|refactor|perf|docs|test|chore|build|ci|style|revert)(?:\\([^)]*\\))?\\s*:\\s*");

    private static final Set<String> WEAK_DETAIL_WORD = Set.of(
            "fix", "update", "merge", "bump", "chore", "wip", "lint", "deps", "commit", "pr");
    private static final Set<String> LEADING_VERB_TOKENS = Set.of(
            "add", "introduce", "implement", "update", "refactor", "fix", "remove", "create", "drop", "merge", "bump", "chore");
    private static final Set<String> WEAK_TRAILING_TOKENS = Set.of("with", "and", "for", "to", "of", "in", "on", "at");
    private static final Set<String> WEAK_INTERIOR_TOKENS = Set.of("and", "or");
    private static final Map<String, String> DISPLAY_CANON = Map.ofEntries(
            Map.entry("github", "GitHub"), Map.entry("gitlab", "GitLab"), Map.entry("json", "JSON"),
            Map.entry("ui", "UI"), Map.entry("s3", "S3"), Map.entry("sftp", "SFTP"), Map.entry("readme", "README"),
            Map.entry("ollama", "Ollama"), Map.entry("api", "API"), Map.entry("aws", "AWS"), Map.entry("sql", "SQL"),
            Map.entry("http", "HTTP"), Map.entry("https", "HTTPS"), Map.entry("localstack", "LocalStack"));

    public record Result(ChapterMaterialDTO material, ChapterSourceDTO source) {
    }

    public Result build(List<RawActivity> activities, String provider) {
        String p = provider == null || provider.isBlank() ? "github" : provider.trim().toLowerCase(Locale.ROOT);

        Map<String, List<RawActivity>> byRepo = new LinkedHashMap<>();
        for (RawActivity a : activities) {
            String r = a.repo() == null ? "" : a.repo().trim();
            if (r.isEmpty()) {
                continue;
            }
            byRepo.computeIfAbsent(r, k -> new ArrayList<>()).add(a);
        }
        if (byRepo.isEmpty()) {
            return new Result(new ChapterMaterialDTO(List.of(), neutralThread()), new ChapterSourceDTO(p, 0, 0, 0));
        }

        record Scored(String repo, int score, List<RawActivity> acts) {
        }
        List<Scored> repos = new ArrayList<>();
        byRepo.forEach((repo, acts) -> repos.add(new Scored(repo, scoreRepo(acts), acts)));
        repos.sort(Comparator.comparingInt(Scored::score).reversed().thenComparing(Scored::repo));

        int scanned = repos.size();
        List<Scored> main = new ArrayList<>();
        for (Scored r : repos) {
            if (main.size() >= 5) {
                break;
            }
            if (r.score() >= 2) {
                main.add(r);
            }
        }
        if (main.isEmpty()) {
            main.add(repos.get(0));
        }

        List<MaterialFragmentDTO> frags = new ArrayList<>();
        for (Scored m : main) {
            List<String> details = extractDetailPhrases(m.acts());
            if (details.isEmpty()) {
                continue;
            }
            frags.add(new MaterialFragmentDTO(m.repo(), shortRepoLabel(m.repo()), details));
        }

        int mainShown = frags.size();
        int smaller = Math.max(0, scanned - mainShown);
        var source = new ChapterSourceDTO(p, mainShown, smaller, scanned);
        return new Result(new ChapterMaterialDTO(frags, neutralThread()), source);
    }

    private static MaterialThreadDTO neutralThread() {
        return new MaterialThreadDTO("Activity trace",
                "These slips are factual; your generated thread replaces this block.");
    }

    private static int scoreRepo(List<RawActivity> acts) {
        int n = 0;
        for (RawActivity a : acts) {
            n++;
            if (ActivityKind.PULL_REQUEST.equals(a.type())) {
                n += 2;
            } else if (ActivityKind.ISSUE.equals(a.type())) {
                n += 1;
            }
        }
        return n;
    }

    private static String summaryOf(RawActivity a) {
        String title = a.title() == null ? "" : a.title();
        String desc = a.description() == null ? "" : a.description();
        return (title + ": " + desc).trim();
    }

    private List<String> extractDetailPhrases(List<RawActivity> acts) {
        Set<String> seen = new LinkedHashSet<>();
        List<String> out = new ArrayList<>();
        for (RawActivity a : acts) {
            String line = summaryOf(a);
            if (line.isEmpty()) {
                continue;
            }
            line = COMMIT_TYPE_PREFIX.matcher(line).replaceAll("");
            line = String.join(" ", line.split("\\s+")).trim();
            if (line.isEmpty()) {
                continue;
            }
            String phrase = normalizeFragmentPhrase(phraseFromLine(line));
            if (phrase.isEmpty() || isWeakPhrase(phrase)) {
                continue;
            }
            if (seen.add(phrase.toLowerCase(Locale.ROOT))) {
                out.add(phrase);
                if (out.size() >= 4) {
                    break;
                }
            }
        }
        return out;
    }

    private static String phraseFromLine(String line) {
        List<String> words = tokenizeWords(line);
        if (words.size() < 2) {
            return "";
        }
        int n = Math.min(words.size(), 4);
        return String.join(" ", words.subList(0, n));
    }

    private static List<String> tokenizeWords(String s) {
        List<String> words = new ArrayList<>();
        StringBuilder cur = new StringBuilder();
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (Character.isLetterOrDigit(c) || c == '-' || c == '_') {
                cur.append(c);
            } else if (cur.length() > 0) {
                words.add(cur.toString().toLowerCase(Locale.ROOT));
                cur.setLength(0);
            }
        }
        if (cur.length() > 0) {
            words.add(cur.toString().toLowerCase(Locale.ROOT));
        }
        return words;
    }

    private static boolean isWeakPhrase(String phrase) {
        if (phrase.contains("...") || phrase.contains("…")) {
            return true;
        }
        String[] ws = phrase.toLowerCase(Locale.ROOT).split("\\s+");
        if (ws.length < 2) {
            return true;
        }
        int weak = 0;
        for (String w : ws) {
            if (WEAK_DETAIL_WORD.contains(w)) {
                weak++;
            }
        }
        return weak >= ws.length;
    }

    private static String shortRepoLabel(String repo) {
        String[] parts = repo.split("/");
        return parts.length >= 2 ? parts[parts.length - 1].trim() : repo.trim();
    }

    private static String normalizeFragmentPhrase(String s) {
        s = s == null ? "" : s.trim().toLowerCase(Locale.ROOT);
        if (s.isEmpty() || s.contains("...") || s.contains("…")) {
            return "";
        }
        List<String> ws = new ArrayList<>(List.of(s.split("\\s+")));
        while (!ws.isEmpty() && LEADING_VERB_TOKENS.contains(ws.get(0))) {
            ws.remove(0);
        }
        ws = dropInteriorWeak(ws);
        while (!ws.isEmpty() && WEAK_TRAILING_TOKENS.contains(ws.get(ws.size() - 1))) {
            ws.remove(ws.size() - 1);
        }
        if (ws.size() < 2) {
            return "";
        }
        if (ws.size() > 4) {
            ws = ws.subList(0, 4);
        }
        while (ws.size() > 1 && WEAK_TRAILING_TOKENS.contains(ws.get(ws.size() - 1))) {
            ws.remove(ws.size() - 1);
        }
        if (ws.size() < 2) {
            return "";
        }
        List<String> parts = new ArrayList<>();
        for (String w : ws) {
            parts.add(formatDisplayWord(w));
        }
        return String.join(" ", parts);
    }

    private static List<String> dropInteriorWeak(List<String> ws) {
        List<String> out = new ArrayList<>();
        for (int i = 0; i < ws.size(); i++) {
            String w = ws.get(i);
            if (WEAK_INTERIOR_TOKENS.contains(w) && i > 0 && i < ws.size() - 1) {
                continue;
            }
            out.add(w);
        }
        return out;
    }

    private static String formatDisplayWord(String w) {
        w = w == null ? "" : w.trim().toLowerCase(Locale.ROOT);
        if (w.isEmpty()) {
            return "";
        }
        String canon = DISPLAY_CANON.get(w);
        if (canon != null) {
            return canon;
        }
        return Character.toUpperCase(w.charAt(0)) + w.substring(1);
    }
}
