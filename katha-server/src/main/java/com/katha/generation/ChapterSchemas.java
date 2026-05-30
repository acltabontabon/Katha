package com.katha.generation;

/**
 * Ollama structured-output JSON schemas (verbatim from Go {@code generation/modeljson/schemas.go}).
 * Passed into {@code OllamaChatOptions.format(...)} as a parsed Map; {@code "json"} is used as the
 * fallback format string.
 */
public final class ChapterSchemas {

    public static final String CHAPTER =
            "{\"type\":\"object\",\"properties\":{\"chapter\":{\"type\":\"object\",\"properties\":{\"title\":{\"type\":\"string\"},\"openingLine\":{\"type\":\"string\"},\"body\":{\"type\":\"array\",\"minItems\":2,\"maxItems\":4,\"items\":{\"type\":\"string\"}},\"closingLine\":{\"type\":[\"string\",\"null\"]},\"tags\":{\"type\":\"array\",\"minItems\":2,\"maxItems\":5,\"items\":{\"type\":\"string\"}},\"carryForward\":{\"type\":\"object\",\"properties\":{\"version\":{\"type\":\"integer\"},\"takeaway\":{\"type\":\"string\"},\"keepGoingWith\":{\"type\":\"array\",\"maxItems\":4,\"items\":{\"type\":\"string\"}},\"whatMovedForward\":{\"type\":\"string\"},\"whyItMattered\":{\"type\":\"string\"},\"whatToContinue\":{\"type\":\"string\"},\"oneSentence\":{\"type\":\"string\"},\"whatMovedForwardLines\":{\"type\":\"array\",\"maxItems\":5,\"items\":{\"type\":\"string\"}},\"whatThisSays\":{\"type\":\"string\"}},\"required\":[\"version\"]}},\"required\":[\"title\",\"openingLine\",\"body\",\"closingLine\",\"tags\",\"carryForward\"]}},\"required\":[\"chapter\"]}";

    public static final String CHAPTER_YTD =
            "{\"type\":\"object\",\"properties\":{\"chapter\":{\"type\":\"object\",\"properties\":{\"title\":{\"type\":\"string\"},\"openingLine\":{\"type\":\"string\"},\"body\":{\"type\":\"array\",\"minItems\":2,\"maxItems\":3,\"items\":{\"type\":\"string\"}},\"closingLine\":{\"type\":[\"string\",\"null\"]},\"tags\":{\"type\":\"array\",\"minItems\":2,\"maxItems\":5,\"items\":{\"type\":\"string\"}},\"carryForward\":{\"type\":\"object\",\"properties\":{\"version\":{\"type\":\"integer\"},\"takeaway\":{\"type\":\"string\"},\"keepGoingWith\":{\"type\":\"array\",\"maxItems\":4,\"items\":{\"type\":\"string\"}},\"whatMovedForward\":{\"type\":\"string\"},\"whyItMattered\":{\"type\":\"string\"},\"whatToContinue\":{\"type\":\"string\"},\"oneSentence\":{\"type\":\"string\"},\"whatMovedForwardLines\":{\"type\":\"array\",\"minItems\":2,\"maxItems\":4,\"items\":{\"type\":\"string\"}},\"whatThisSays\":{\"type\":\"string\"}},\"required\":[\"version\",\"oneSentence\",\"whatMovedForwardLines\",\"whatThisSays\",\"whatToContinue\"]}},\"required\":[\"title\",\"openingLine\",\"body\",\"closingLine\",\"tags\",\"carryForward\"]}},\"required\":[\"chapter\"]}";

    public static final String REPAIR_TITLE =
            "{\"type\":\"object\",\"properties\":{\"title\":{\"type\":\"string\"}},\"required\":[\"title\"]}";

    public static final String REPAIR_CLOSING =
            "{\"type\":\"object\",\"properties\":{\"closingLine\":{\"type\":[\"string\",\"null\"]}},\"required\":[\"closingLine\"]}";

    private ChapterSchemas() {
    }

    public static String chapterFormat(boolean yearToDate) {
        return yearToDate ? CHAPTER_YTD : CHAPTER;
    }
}
