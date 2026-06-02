package com.katha.quality;

import com.katha.dto.ChapterCarryForwardDTO;
import com.katha.dto.ChapterMaterialDTO;
import com.katha.dto.ChapterNarrativeDTO;
import com.katha.dto.MaterialFragmentDTO;
import com.katha.dto.MaterialThreadDTO;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.regex.Pattern;
import org.springframework.stereotype.Component;

/**
 * Stateless guardrails for a freshly generated chapter — validates the title and closing line
 * against the current run's material only. Ports Go {@code internal/quality} ({@code validate_title}
 * and {@code validate_closing}); the Go validator only populates Title and ClosingLine issues.
 */
@Component
public class ChapterValidator {

    public record Issues(List<String> title, List<String> closingLine) {
        public boolean any() {
            return !title.isEmpty() || !closingLine.isEmpty();
        }

        public boolean onlyClosing() {
            return title.isEmpty() && !closingLine.isEmpty();
        }

        public List<String> flatten() {
            List<String> out = new ArrayList<>(title);
            out.addAll(closingLine);
            return out;
        }
    }

    public Issues validate(ChapterNarrativeDTO ch, ChapterMaterialDTO material, String writingMode) {
        MaterialThreadDTO thread = material != null ? material.thread() : null;
        List<MaterialFragmentDTO> frags = material != null && material.fragments() != null
                ? material.fragments() : List.of();
        return new Issues(validateTitle(ch, frags, thread), validateClosing(ch, thread, frags, writingMode));
    }

    // ---- title -------------------------------------------------------------

    private static final Pattern REPO_LIST_TITLE = Pattern.compile("^[A-Z][\\w-]*,\\s+[A-Z][\\w-]*,\\s+and\\s+.+$");

    private static final Set<String> TITLE_STORY_VERBS = Set.of(
            "started", "start", "became", "become", "making", "make", "made", "got", "getting", "found", "find",
            "took", "take", "held", "hold", "holding", "visible", "fragile", "connect", "connected", "connecting",
            "trust", "trusted", "cleaner", "clean", "cleaning", "cleaned", "clearer", "clear", "clearly", "less",
            "more", "real", "easier", "easy", "shape", "shapes", "shaped", "showing", "showed", "began", "begin",
            "talking", "talked", "speak", "spoke", "names", "named", "naming", "show", "seams", "seam", "guessing",
            "guessed", "month", "week", "path", "paths", "giving", "give", "gave", "needed", "need", "fixing",
            "fixed", "fix", "smaller", "tighter", "tighten", "where", "when", "from", "through", "into");

    private static final List<String> TITLE_WEAK_KATHA_WORDS = List.of(
            "quiet", "shaping", "foundation", "foundations", "thread", "pieces", "piece");

    private static final List<String> TITLE_CORPORATE_TOKENS = List.of(
            "improvements", "improvement", "enhancements", "enhancement", "optimization", "optimisation",
            "alignment", "integration", "progress", "refactoring");

    private static final List<String> TITLE_BANNED_PHRASES = List.of(
            "quiet refinement", "laying groundwork", "laying the groundwork", "building foundations",
            "building the foundations", "building foundation", "shaping pieces", "paths and puzzles",
            "path and puzzle", "integration and improvement", "setup and tooling", "setup work",
            "progress across projects", "refactoring and tooling", "tooling improvements",
            "refactoring and improvements", "project updates");

    private static final List<String> TITLE_GENERIC_PAIRS = List.of(
            "refactoring and", "building and", "tooling and", "setup and",
            "progress and", "integration and", "improvements and");

    private List<String> validateTitle(ChapterNarrativeDTO ch, List<MaterialFragmentDTO> frags, MaterialThreadDTO thread) {
        List<String> issues = new ArrayList<>();
        String title = ch.title() == null ? "" : ch.title().trim();
        if (title.isEmpty()) {
            issues.add("title: empty");
            return issues;
        }
        String tl = title.toLowerCase(Locale.ROOT);
        List<String> names = fragmentDisplayNames(frags);

        if (REPO_LIST_TITLE.matcher(title).matches()) {
            issues.add("title: comma-separated catalog pattern (X, Y, and Z)");
        }
        if (countChar(title, ',') >= 2 && tl.contains(" and ") && !titleStorySignal(tl)) {
            issues.add("title: reads like a list of items rather than a journal moment");
        }
        int nMatch = countMaterialNamesInTitle(title, names);
        if (nMatch >= 2 && !titleStorySignal(tl) && !titlePossessiveProjectArc(title, names)) {
            issues.add("title: multiple project names without a clear movement verb");
        }
        for (String p : TITLE_BANNED_PHRASES) {
            if (tl.contains(p)) {
                issues.add("title: generic Katha cliché or banned phrase");
                break;
            }
        }
        for (String tok : TITLE_CORPORATE_TOKENS) {
            if (containsWholeWord(tl, tok)) {
                issues.add("title: corporate or abstract label vocabulary");
                break;
            }
        }
        if (titleGenericNounPile(tl)) {
            issues.add("title: generic noun pile (e.g. refactoring and tooling)");
        }
        List<String> contentToks = materialContentTokens(thread, frags);
        double overlap = concreteOverlapScore(title, contentToks);
        if (!titleStorySignal(tl)) {
            for (String w : TITLE_WEAK_KATHA_WORDS) {
                if (containsWholeWord(tl, w) && overlap < 0.15) {
                    issues.add("title: overused Katha word without grounding in concrete material");
                    break;
                }
            }
        }
        return issues;
    }

    private static List<String> fragmentDisplayNames(List<MaterialFragmentDTO> frags) {
        Set<String> seen = new LinkedHashSet<>();
        List<String> out = new ArrayList<>();
        for (MaterialFragmentDTO f : frags) {
            String l = f.label() == null ? "" : f.label().trim();
            if (!l.isEmpty() && seen.add(l.toLowerCase(Locale.ROOT))) {
                out.add(l);
            }
            String src = f.source() == null ? "" : f.source().trim();
            if (src.isEmpty()) {
                continue;
            }
            String base = src;
            int i = src.lastIndexOf('/');
            if (i >= 0 && i + 1 < src.length()) {
                base = src.substring(i + 1).trim();
            }
            if (!base.isEmpty() && seen.add(base.toLowerCase(Locale.ROOT))) {
                out.add(base);
            }
        }
        return out;
    }

    private static boolean titleStorySignal(String titleLower) {
        for (String w : TITLE_STORY_VERBS) {
            if (containsWholeWord(titleLower, w)) {
                return true;
            }
        }
        return false;
    }

    private static boolean titlePossessiveProjectArc(String title, List<String> names) {
        String tl = title.toLowerCase(Locale.ROOT).trim();
        for (String n : names) {
            n = n.trim();
            if (n.length() < 2) {
                continue;
            }
            String low = n.toLowerCase(Locale.ROOT);
            if (tl.contains(low + "'s") || tl.contains(low + "’s")) {
                return titleStorySignal(tl);
            }
        }
        return false;
    }

    private static int countMaterialNamesInTitle(String title, List<String> names) {
        String tl = title.toLowerCase(Locale.ROOT).trim();
        int n = 0;
        for (String name : names) {
            name = name.trim();
            if (name.length() >= 2 && containsWholeWord(tl, name.toLowerCase(Locale.ROOT))) {
                n++;
            }
        }
        return n;
    }

    private static boolean titleGenericNounPile(String tl) {
        if (!tl.contains(" and ")) {
            return false;
        }
        if (titleStorySignal(tl)) {
            return false;
        }
        for (String p : TITLE_GENERIC_PAIRS) {
            if (tl.contains(p)) {
                return true;
            }
        }
        return false;
    }

    // ---- closing line ------------------------------------------------------

    private static final int CLOSING_MIN_WORDS = 8;
    private static final int CLOSING_MAX_WORDS = 28;
    private static final double SIMILAR_TITLE_JACCARD = 0.75;
    private static final double SIMILAR_CARRY_JACCARD = 0.72;
    private static final double MATERIAL_OVERLAP_MIN = 0.16;

    private static final Pattern MONTHLY_WORDING = Pattern.compile("(?i)\\b(the month|this month)\\b");
    private static final Pattern INTERIOR_SENTENCE = Pattern.compile("[.!?][\"']?\\s+\\p{L}");

    private static final List<String> CLOSING_ALWAYS_BANNED = List.of(
            "quiet promise", "quiet shaping", "felt real", "began to take shape", "pieces started to connect",
            "laying groundwork", "laying the groundwork", "foundation was laid", "the foundation was laid",
            "progress was made", "meaningful progress", "clear path forward", "tools began to take shape",
            "the tools began to take shape", "progress was made across projects", "could be trusted",
            "someone could follow", "the setup felt", "the work was about");

    private static final List<Pattern> CLOSING_ALWAYS_BANNED_RE = List.of(
            Pattern.compile("(?i)\\bjourney\\b"), Pattern.compile("(?i)\\bmoved forward\\b"));

    private static final List<Pattern> CLOSING_STRUCTURAL_BANNED = List.of(
            Pattern.compile("(?i)\\bstopped being\\b.*\\bstarted\\b"),
            Pattern.compile("(?i)\\bmattered because\\b"),
            Pattern.compile("(?i)\\bpath\\b[^.?!]{0,40}\\bcould follow\\b"),
            Pattern.compile("(?i)\\bpieces\\b[^.?!]{0,30}\\bfit\\b"),
            Pattern.compile("(?i)\\bthe real work was not\\b[^.?!]*\\bit was\\b"),
            Pattern.compile("(?i)\\b\\w+\\s+only\\s+works\\s+when\\b"),
            Pattern.compile("(?i)\\bI understood\\b[^.?!]*\\bonce\\b"));

    private static final List<Pattern> CLOSING_FAKE_DEPTH = List.of(
            Pattern.compile("(?i)\\bfelt like\\b"), Pattern.compile("(?i)\\bbecame real\\b"),
            Pattern.compile("(?i)\\bit was a reminder that\\b"), Pattern.compile("(?i)\\bthis showed that\\b"),
            Pattern.compile("(?i)\\bthe chapter was about\\b"));

    private static final Pattern CLOSING_VACUOUS = Pattern.compile("(?i)\\b(improved|got better)\\b");
    private static final Pattern CLOSING_REFINEMENT = Pattern.compile("(?i)\\brefinement\\b");

    private static final List<Pattern> CLOSING_HINGE = List.of(
            Pattern.compile("(?i)\\bbecause\\b"), Pattern.compile("(?i)\\bwhen\\b"), Pattern.compile("(?i)\\bonce\\b"),
            Pattern.compile("(?i)\\bafter\\b"), Pattern.compile("(?i)\\bby\\b"), Pattern.compile("(?i)\\binstead of\\b"));

    private static final List<String> GENERIC_CLOSING_PHRASES = List.of(
            "paths, puzzles", "puzzles, and quiet", "quiet shaping", "laying groundwork", "laying the groundwork",
            "pieces of a larger story", "quiet refinement", "piece of a larger", "larger story");

    private List<String> validateClosing(ChapterNarrativeDTO ch, MaterialThreadDTO thread,
                                         List<MaterialFragmentDTO> frags, String writingMode) {
        if (ch.closingLine() == null) {
            return List.of();
        }
        String raw = ch.closingLine().trim();
        if (raw.isEmpty()) {
            return List.of();
        }
        List<String> issues = new ArrayList<>();
        String lower = raw.toLowerCase(Locale.ROOT);
        int n = raw.isEmpty() ? 0 : raw.trim().split("\\s+").length;
        if (n < CLOSING_MIN_WORDS) {
            issues.add("closingLine: below min word count for this field");
        }
        if (n > CLOSING_MAX_WORDS) {
            issues.add("closingLine: exceeds max word count for this field");
        }
        if (INTERIOR_SENTENCE.matcher(raw).find()) {
            issues.add("closingLine: must be exactly one sentence");
        }
        if (!"monthly_arc".equals(writingMode) && MONTHLY_WORDING.matcher(raw).find()) {
            issues.add("closingLine: monthly framing is only allowed in monthly_arc mode");
        }
        if (anyMatch(CLOSING_STRUCTURAL_BANNED, lower)) {
            issues.add("closingLine: matches a banned repetitive sentence shape");
        }
        if (closingAlwaysBanned(lower)) {
            issues.add("closingLine: banned stock or fake-poetic phrasing");
        }
        if (anyMatch(CLOSING_FAKE_DEPTH, lower) && !hasConcreteHinge(lower)) {
            issues.add("closingLine: fake-depth phrasing without a concrete hinge (because, when, once, after, by, instead of, or not … but)");
        }
        if (CLOSING_VACUOUS.matcher(lower).find() && !hasConcreteHinge(lower)) {
            issues.add("closingLine: vague improvement without a concrete hinge");
        }
        if (CLOSING_REFINEMENT.matcher(lower).find() && !hasConcreteHinge(lower)) {
            issues.add("closingLine: refinement wording without a concrete hinge");
        }
        List<String> anchors = materialAnchors(thread, frags);
        if (genericStockClosing(lower, anchoredInMaterial(lower, anchors))) {
            issues.add("closingLine: generic stock phrasing without concrete anchor from this chapter's material");
        }
        if (!groundedInMaterial(raw, thread, frags, anchors)) {
            issues.add("closingLine: not grounded in concrete terms from this chapter's material");
        }
        String title = ch.title() == null ? "" : ch.title().trim();
        if (!title.isEmpty() && jaccard(wordTokens(raw), wordTokens(title)) >= SIMILAR_TITLE_JACCARD) {
            issues.add("closingLine: too similar to chapter title");
        }
        String opening = ch.openingLine() == null ? "" : ch.openingLine().trim();
        if (!opening.isEmpty() && jaccard(wordTokens(raw), wordTokens(opening)) >= SIMILAR_TITLE_JACCARD) {
            issues.add("closingLine: too similar to chapter.openingLine");
        }
        ChapterCarryForwardDTO cf = ch.carryForward();
        if (cf != null && cf.version() != null && cf.version() == 2) {
            String os = cf.oneSentence() == null ? "" : cf.oneSentence().trim();
            if (!os.isEmpty()) {
                if (normalize(os).equals(normalize(raw))) {
                    issues.add("closingLine: must not repeat carryForward.oneSentence");
                } else if (jaccard(wordTokens(raw), wordTokens(os)) >= SIMILAR_CARRY_JACCARD) {
                    issues.add("closingLine: too similar to carryForward.oneSentence");
                }
            }
            if ("field_note".equals(writingMode)) {
                String ta = cf.takeaway() == null ? "" : cf.takeaway().trim();
                if (!ta.isEmpty()) {
                    if (normalize(ta).equals(normalize(raw))) {
                        issues.add("closingLine: must not repeat carryForward.takeaway");
                    } else if (jaccard(wordTokens(raw), wordTokens(ta)) >= SIMILAR_CARRY_JACCARD) {
                        issues.add("closingLine: too similar to carryForward.takeaway");
                    }
                }
            }
        }
        return issues;
    }

    private static boolean closingAlwaysBanned(String lower) {
        for (String p : CLOSING_ALWAYS_BANNED) {
            if (lower.contains(p)) {
                return true;
            }
        }
        return anyMatch(CLOSING_ALWAYS_BANNED_RE, lower);
    }

    private static boolean hasConcreteHinge(String lower) {
        if (anyMatch(CLOSING_HINGE, lower)) {
            return true;
        }
        // "not ... but" within 14 tokens
        List<String> toks = wordTokens(lower);
        for (int i = 0; i < toks.size(); i++) {
            if (!toks.get(i).equals("not")) {
                continue;
            }
            for (int j = i + 1; j < toks.size() && j <= i + 14; j++) {
                if (toks.get(j).equals("but")) {
                    return true;
                }
            }
        }
        return false;
    }

    private static List<String> materialAnchors(MaterialThreadDTO thread, List<MaterialFragmentDTO> frags) {
        List<String> anchors = new ArrayList<>();
        if (thread != null) {
            addAnchor(anchors, thread.label());
            if (thread.summary() != null) {
                for (String p : thread.summary().split("\\s+")) {
                    if (p.length() >= 4) {
                        addAnchor(anchors, trimPunct(p));
                    }
                }
            }
        }
        for (MaterialFragmentDTO f : frags) {
            addAnchor(anchors, f.label());
            String src = f.source() == null ? "" : f.source().trim();
            int i = src.lastIndexOf('/');
            if (i >= 0 && i + 1 < src.length()) {
                addAnchor(anchors, src.substring(i + 1));
            }
            addAnchor(anchors, src);
            if (f.details() != null) {
                for (String d : f.details()) {
                    d = d == null ? "" : d.trim();
                    if (d.length() >= 3) {
                        addAnchor(anchors, d);
                    }
                    for (String w : d.split("\\s+")) {
                        w = trimPunct(w);
                        if (w.length() >= 4) {
                            addAnchor(anchors, w);
                        }
                    }
                }
            }
        }
        return anchors;
    }

    private static void addAnchor(List<String> anchors, String s) {
        if (s == null) {
            return;
        }
        s = s.toLowerCase(Locale.ROOT).trim();
        if (s.length() >= 2) {
            anchors.add(s);
        }
    }

    private static boolean anchoredInMaterial(String lowerClosing, List<String> anchors) {
        for (String a : anchors) {
            if (!a.isEmpty() && lowerClosing.contains(a)) {
                return true;
            }
        }
        return false;
    }

    private static boolean groundedInMaterial(String raw, MaterialThreadDTO thread, List<MaterialFragmentDTO> frags,
                                              List<String> anchors) {
        if (anchoredInMaterial(raw.toLowerCase(Locale.ROOT), anchors)) {
            return true;
        }
        return concreteOverlapScore(raw, materialContentTokens(thread, frags)) >= MATERIAL_OVERLAP_MIN;
    }

    private static boolean genericStockClosing(String lower, boolean anchored) {
        if (anchored) {
            return false;
        }
        for (String p : GENERIC_CLOSING_PHRASES) {
            if (lower.contains(p)) {
                return true;
            }
        }
        return false;
    }

    // ---- shared helpers ----------------------------------------------------

    private static List<String> materialContentTokens(MaterialThreadDTO thread, List<MaterialFragmentDTO> frags) {
        List<String> all = new ArrayList<>();
        if (thread != null) {
            all.addAll(wordTokens(thread.label()));
            all.addAll(wordTokens(thread.summary()));
        }
        for (MaterialFragmentDTO f : frags) {
            all.addAll(wordTokens(f.label()));
            if (f.details() != null) {
                for (String d : f.details()) {
                    all.addAll(wordTokens(d));
                }
            }
        }
        return all;
    }

    private static double concreteOverlapScore(String title, List<String> contentToks) {
        if (contentToks.isEmpty()) {
            return 0;
        }
        List<String> tt = wordTokens(title);
        if (tt.isEmpty()) {
            return 0;
        }
        Set<String> set = new LinkedHashSet<>();
        for (String w : contentToks) {
            if (w.length() >= 4) {
                set.add(w);
            }
        }
        if (set.isEmpty()) {
            return 0;
        }
        int hit = 0;
        for (String w : tt) {
            if (w.length() >= 4 && set.contains(w)) {
                hit++;
            }
        }
        return (double) hit / tt.size();
    }

    private static List<String> wordTokens(String s) {
        List<String> out = new ArrayList<>();
        if (s == null) {
            return out;
        }
        for (String w : s.toLowerCase(Locale.ROOT).split("\\s+")) {
            w = trimPunct(w);
            if (!w.isEmpty()) {
                out.add(w);
            }
        }
        return out;
    }

    private static double jaccard(List<String> a, List<String> b) {
        if (a.isEmpty() && b.isEmpty()) {
            return 1;
        }
        if (a.isEmpty() || b.isEmpty()) {
            return 0;
        }
        Set<String> setA = new LinkedHashSet<>(a);
        int inter = 0;
        for (String w : b) {
            if (setA.contains(w)) {
                inter++;
            }
        }
        Set<String> union = new LinkedHashSet<>(a);
        union.addAll(b);
        return union.isEmpty() ? 0 : (double) inter / union.size();
    }

    private static String normalize(String s) {
        return String.join(" ", wordTokens(s));
    }

    private static boolean containsWholeWord(String haystackLower, String word) {
        if (word == null || word.isEmpty()) {
            return false;
        }
        return Pattern.compile("(?i)\\b" + Pattern.quote(word) + "\\b").matcher(haystackLower).find();
    }

    private static boolean anyMatch(List<Pattern> patterns, String s) {
        for (Pattern p : patterns) {
            if (p.matcher(s).find()) {
                return true;
            }
        }
        return false;
    }

    private static int countChar(String s, char c) {
        int n = 0;
        for (int i = 0; i < s.length(); i++) {
            if (s.charAt(i) == c) {
                n++;
            }
        }
        return n;
    }

    private static String trimPunct(String w) {
        int start = 0;
        int end = w.length();
        while (start < end && !Character.isLetterOrDigit(w.charAt(start))) {
            start++;
        }
        while (end > start && !Character.isLetterOrDigit(w.charAt(end - 1))) {
            end--;
        }
        return w.substring(start, end);
    }
}
