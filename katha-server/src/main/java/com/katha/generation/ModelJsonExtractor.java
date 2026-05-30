package com.katha.generation;

import java.util.regex.Pattern;

/**
 * Recovers a JSON object from raw model output. Ports Go {@code generation/modeljson}: strip
 * &lt;think&gt;/&lt;thinking&gt;/&lt;redacted_thinking&gt; blocks, strip markdown fences (≤4 passes),
 * then extract the first balanced {@code {...}}/{@code [...]} respecting string literals and escapes.
 */
public final class ModelJsonExtractor {

    private static final Pattern THINKING = Pattern.compile(
            "(?is)<think>.*?</think>|<thinking>.*?</thinking>|<redacted_thinking>.*?</redacted_thinking>");

    public record Diagnostics(boolean detectedThinking, boolean detectedFence, boolean detectedCandidate,
                              String extractedPreview) {
    }

    private ModelJsonExtractor() {
    }

    public static boolean hadThinking(String raw) {
        return raw != null && THINKING.matcher(raw).find();
    }

    /** Extracts a balanced JSON value, or empty string if none found. */
    public static String extract(String raw) {
        if (raw == null) {
            return "";
        }
        String s = THINKING.matcher(raw).replaceAll("");
        s = stripMarkdownFences(s);
        return extractBalanced(s.trim());
    }

    static String stripMarkdownFences(String s) {
        String out = s.trim();
        for (int pass = 0; pass < 4; pass++) {
            String before = out;
            if (out.startsWith("```")) {
                int nl = out.indexOf('\n');
                out = nl >= 0 ? out.substring(nl + 1) : out.substring(3);
            }
            out = out.trim();
            if (out.endsWith("```")) {
                out = out.substring(0, out.length() - 3).trim();
            }
            if (out.equals(before)) {
                break;
            }
        }
        return out;
    }

    static String extractBalanced(String s) {
        int start = -1;
        char open = 0;
        char close = 0;
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c == '{') {
                start = i;
                open = '{';
                close = '}';
                break;
            }
            if (c == '[') {
                start = i;
                open = '[';
                close = ']';
                break;
            }
        }
        if (start < 0) {
            return "";
        }
        int depth = 0;
        boolean inString = false;
        boolean escaped = false;
        for (int i = start; i < s.length(); i++) {
            char c = s.charAt(i);
            if (inString) {
                if (escaped) {
                    escaped = false;
                } else if (c == '\\') {
                    escaped = true;
                } else if (c == '"') {
                    inString = false;
                }
                continue;
            }
            if (c == '"') {
                inString = true;
            } else if (c == open) {
                depth++;
            } else if (c == close) {
                depth--;
                if (depth == 0) {
                    return s.substring(start, i + 1);
                }
            }
        }
        return "";
    }
}
