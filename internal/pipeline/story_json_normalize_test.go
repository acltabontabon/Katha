package pipeline

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCrossRepoSynthesisFromMap_NarrativePlan(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"periodSummary":         "Shipped reliability work.",
		"dominantThemes":        []interface{}{"reliability"},
		"storyType":             "short_note",
		"mainThread":            "Retries and timeouts",
		"narrativeWhyItMatters": "Fewer noisy failures",
		"concreteEvidence":      []interface{}{"fix: retry backoff", "test: timeout suite"},
		"paragraphPlan":         "One paragraph only",
	}
	out := crossRepoSynthesisFromMap(m)
	if out.StoryType != "short_note" {
		t.Fatalf("storyType: %q", out.StoryType)
	}
	if out.MainThread != "Retries and timeouts" {
		t.Fatalf("mainThread: %q", out.MainThread)
	}
	if out.NarrativeWhyItMatters != "Fewer noisy failures" {
		t.Fatalf("narrativeWhyItMatters: %q", out.NarrativeWhyItMatters)
	}
	if !strings.Contains(out.ConcreteEvidence, "retry backoff") {
		t.Fatalf("concreteEvidence: %q", out.ConcreteEvidence)
	}
}

func TestNormalizeStringSlice_String(t *testing.T) {
	t.Parallel()
	got := normalizeStringSlice("solo")
	if len(got) != 1 || got[0] != "solo" {
		t.Fatalf("got %#v", got)
	}
}

func TestNormalizeStringSlice_ObjectAsMap(t *testing.T) {
	t.Parallel()
	input := map[string]interface{}{
		"payments": "hardening retries",
		"auth":     "session refresh",
	}
	got := normalizeStringSlice(input)
	if len(got) != 2 {
		t.Fatalf("expected 2 entries, got %#v", got)
	}
}

func TestParseModelOutput_TrailingCommaRepair(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"S.","opening":"First sentence here with enough length. Second sentence with r/a detail.","keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"topProjects":[{"repo":"r/a","summary":"x","whyItMatters":"y","activityCount":0,"evidence":[]},],}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if out.Title != "T" || len(out.TopProjects) != 1 {
		t.Fatalf("got %#v err=%v", out, err)
	}
}

func TestNormalizeTopProjects_StringEntries(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"S","opening":"A. B.","topProjects":["acme/api — ship auth flow", "acme/web — tighten validation"],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[]}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.TopProjects) != 2 || out.TopProjects[0].Repo != "acme/api" || out.TopProjects[1].Repo != "acme/web" {
		t.Fatalf("topProjects: %#v", out.TopProjects)
	}
}

func TestParseModelOutput_MinimalValid(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"One-line subtitle.","opening":"First sentence about real work. Second sentence with repo/name detail.","keyMoments":["Shipped the reliability fix end to end."],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"topProjects":[]}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if out.Subtitle != "One-line subtitle." {
		t.Fatalf("subtitle: %q", out.Subtitle)
	}
}

func TestParseModelOutput_TopProjectsThemesAsString(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"S","opening":"First. Second.","topProjects":[{"repo":"r/a","summary":"x","whyItMatters":"y","activityCount":3,"themes":"single"}],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[]}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.TopProjects) != 1 || len(out.TopProjects[0].Themes) != 1 {
		t.Fatalf("themes: %#v", out.TopProjects)
	}
}

func TestParseRepoInterpretation_NotableChangesObject(t *testing.T) {
	t.Parallel()
	raw := `{"repo":"acme/api","plainEnglishSummary":"worked on reliability","themes":["stability"],"notableChanges":{"one":"retry queue","two":"timeout handling"},"evidence":["fix: timeout"],"problemsSuggestedByActivity":[],"frictionSignals":[]}`
	out, _, err := parseRepoInterpretation(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.NotableChanges) != 2 {
		t.Fatalf("notableChanges: %#v", out.NotableChanges)
	}
	if len(out.Evidence) != 1 {
		t.Fatalf("evidence: %#v", out.Evidence)
	}
}

func TestParseCrossRepoSynthesis_PeriodSummary(t *testing.T) {
	t.Parallel()
	raw := `{"periodSummary":"solid sprint","dominantThemes":["reliability"],"topProjects":[{"repo":"acme/api","summary":"api work","whyItMatters":"stability","activityCount":3,"evidence":["fix: timeout"]}],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"nextFocus":[]}`
	out, _, err := parseCrossRepoSynthesis(raw, true, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.PeriodSummary != "solid sprint" {
		t.Fatalf("periodSummary: %q", out.PeriodSummary)
	}
	if len(out.DominantThemes) != 1 || out.DominantThemes[0] != "reliability" {
		t.Fatalf("dominantThemes: %#v", out.DominantThemes)
	}
	if len(out.TopProjects) != 1 || out.TopProjects[0].Repo != "acme/api" {
		t.Fatalf("topProjects: %#v", out.TopProjects)
	}
}

func TestParseCrossRepoSynthesis_CompactStage2Hydration(t *testing.T) {
	t.Parallel()
	raw := `{"storyType":"focused_chapter","mainThread":"Hardened auth flows in the API.","primaryRepo":"acme/api","supportingRepoMentions":[],"mustMentionRepos":["acme/api"],"keyEvidence":["fix: refresh token edge case"],"reflectionAngle":"Trust failures looked like flaky tests.","avoidOverstating":["Cross-team coordination"],"titleDirection":"Quiet reliability wins","titleSeeds":["Tightening trust paths"]}`
	inv := []RepoInventoryEntry{{RepoName: "acme/api", Role: RepoRolePrimary, ActivityScore: 10, TotalActivityCount: 5, TopCommitMessages: []string{"fix: refresh token edge case"}}}
	interp := []repoInterpretation{{Repo: "acme/api", PlainEnglishSummary: "API reliability", Themes: []string{"reliability"}, Evidence: []string{"fix: refresh token edge case"}}}
	out, _, err := parseCrossRepoSynthesis(raw, true, inv, interp)
	if err != nil {
		t.Fatal(err)
	}
	if out.PeriodSummary == "" || !strings.Contains(out.PeriodSummary, "Hardened") {
		t.Fatalf("expected hydrated periodSummary, got %q", out.PeriodSummary)
	}
	if out.PrimaryThread.Repo != "acme/api" {
		t.Fatalf("primary thread repo: %q", out.PrimaryThread.Repo)
	}
	if strings.TrimSpace(out.TitleDirection) == "" {
		t.Fatal("expected titleDirection")
	}
}

func TestFinalStoryDraftFromMap_AnchoredKeyMoments(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"title": "T", "subtitle": "Sub", "summary": "S", "opening": "O",
		"keyMoments": []interface{}{
			map[string]interface{}{"text": "Shipped auth", "evidence": []interface{}{"feat: oauth"}},
		},
		"problemsSolved":         []interface{}{},
		"frictionPoints":         []interface{}{},
		"learnings":              []interface{}{},
		"performanceReviewNotes": []interface{}{},
		"nextChapter":            []interface{}{"a", "b"},
		"themes":                 []interface{}{},
		"topProjects":            []interface{}{},
	}
	out := finalStoryDraftFromMap(m)
	if len(out.KeyMoments) != 1 || out.KeyMoments[0] != "Shipped auth" {
		t.Fatalf("keyMoments: %#v", out.KeyMoments)
	}
	if len(out.KeyMomentsEvidence) != 1 || len(out.KeyMomentsEvidence[0]) != 1 {
		t.Fatalf("keyMomentsEvidence: %#v", out.KeyMomentsEvidence)
	}
}

func TestParseModelOutput_FillsMissingStoryExecution(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","storyHook":"Work in acme/api tracked reliability themes this period. The week bent toward smaller safer releases.","storyReflection":"What became clear was that trust failures masqueraded as flaky tests. That reframed where we spent time.","storyMeaning":"The real shift was treating observability as a product surface. We carry that forward before adding more features.","topProjects":["acme/api — hardening"],"keyMoments":["Shipped structured logging around payment webhooks with clearer error trails.","Tightened rollout toggles so migrations stayed reversible."],"problemsSolved":["fixed auth refresh edge case"],"frictionPoints":[],"learnings":[],"performanceReviewNotes":["note"],"nextChapter":["next"],"themes":["reliability"]}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.StoryExecution) == "" {
		t.Fatal("expected backfilled storyExecution")
	}
	if strings.Count(out.Opening, "\n\n") != 3 {
		t.Fatalf("expected four composed paragraphs (three blank gaps), got %q", out.Opening)
	}
}

func TestParseModelOutput_StoryBeatsComposeOpening(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"Sub.","storyHook":"We moved hardening work through acme/api with clear focus on timeouts and retries. Reliability engineering stayed the spine of the week.","storyExecution":"Shipped migration-backed rollout toggles in acme/api. Cut incident noise with structured logging on flaky payment webhooks.","storyReflection":"What kept surprising me was how much the failure modes looked like trust problems, not just missing checks. That lens changed how we prioritized fixes.","storyMeaning":"The takeaway is simpler tooling that tells the truth when something breaks beats dashboards nobody opens. That direction will guide the next wave of work.","topProjects":["acme/api — hardening timeouts","acme/web — validation"],"keyMoments":["Shipped the reliability fix end to end with migrations during the range.","Cut incident noise by adding structured logging around the flaky payment webhook."],"problemsSolved":["solved latency with caching layer and request coalescing in the gateway","fixed auth edge case in refresh token rotation"],"frictionPoints":["retries in CI when docker lost context at times"],"learnings":["learning about test doubles for stable providers here","keeping integration tests near adapter boundary"],"performanceReviewNotes":["delivered scoped features with traceable commits","owned reliability improvements"],"nextChapter":["plan observability follow-ups for the next window","tighten rollout checks on edge tenants"],"themes":["reliability"]}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Opening, "acme/api") || strings.TrimSpace(out.NarrativeSummary) != "" {
		t.Fatalf("opening=%q narrative=%q", out.Opening, out.NarrativeSummary)
	}
	if strings.Count(out.Opening, "\n\n") != 3 {
		t.Fatalf("expected four paragraphs (three blank-line gaps), got %d gaps in %q", strings.Count(out.Opening, "\n\n"), out.Opening)
	}
	if !strings.Contains(out.Opening, "trust problems") {
		t.Fatalf("expected reflection in composed opening: %q", out.Opening)
	}
}

func TestParseModelOutput_NarrativeSummaryWithoutSubtitleOrSummary(t *testing.T) {
	t.Parallel()
	raw := `{"title":"Grounded Title","narrativeSummary":"Long narrative about acme/api work in this range. It continues with more detail here.","opening":"First concrete sentence about the system. Second sentence names acme/api changes.","topProjects":["acme/api — hardening timeouts"],"keyMoments":["Shipped the reliability fix end to end."],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":["reliability"]}`
	out, norm, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !norm {
		t.Fatalf("expected schema normalization (subtitle/summary repair)")
	}
	if strings.TrimSpace(out.Subtitle) == "" || strings.TrimSpace(out.Summary) == "" {
		t.Fatalf("expected derived subtitle/summary, got subtitle=%q summary=%q", out.Subtitle, out.Summary)
	}
	if out.NarrativeSummary == "" {
		t.Fatalf("narrativeSummary missing")
	}
}

func TestParseModelOutput_NarrativeSummarySnakeCase(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T2","narrative_summary":"Snake case body text here with enough content. Second phrase for length.","opening":"One. Two.","topProjects":["acme/z — zed"],"keyMoments":["m"],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[]}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.NarrativeSummary, "Snake case") {
		t.Fatalf("narrative: %q", out.NarrativeSummary)
	}
}

func TestParseModelOutput_NullArraysBecomeEmpty(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T3","narrativeSummary":"Enough narrative text here. More text follows for subtitle derivation.","opening":"A. B.","topProjects":null,"keyMoments":["One substantive moment describing work in this range."],"problemsSolved":null,"frictionPoints":null,"learnings":null,"performanceReviewNotes":null,"nextChapter":null,"themes":null}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if out.TopProjects == nil || out.KeyMoments == nil || out.Themes == nil {
		t.Fatalf("expected non-nil slices, top=%v key=%v themes=%v", out.TopProjects, out.KeyMoments, out.Themes)
	}
	if len(out.TopProjects) != 0 {
		t.Fatalf("topProjects: %#v", out.TopProjects)
	}
}

func TestValidateStage3StoryContract_EmptyStoryParagraphs(t *testing.T) {
	t.Parallel()
	d := &finalStoryDraft{Title: "Present", StoryType: "focused_chapter"}
	err := validateStage3StoryContract(d, map[string]interface{}{"title": "Present"}, "", false)
	if err == nil || !isStoryIncompleteError(err) {
		t.Fatalf("want storyIncompleteError, got %v", err)
	}
}

func TestParseModelOutput_StoryIncompleteMissingTitle(t *testing.T) {
	t.Parallel()
	raw := `{"title":"","storyType":"focused_chapter","storyParagraphs":["Some body text here with enough characters to count as real prose in the chapter body."],"topProjects":[],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[]}`
	_, _, _, err := parseModelOutput(raw, true, false)
	if err == nil || !isStoryIncompleteError(err) {
		t.Fatalf("want storyIncompleteError, got %v", err)
	}
}

func TestParseModelOutput_ShortNotePath(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","storyHook":"We shipped fixes in acme/repo around retries and timeouts this week.","storyExecution":"x","storyReflection":"y","storyMeaning":"z","topProjects":["acme/repo — fixes"],"keyMoments":["Tightened retry handling."],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":["reliability"]}`
	out, _, _, err := parseModelOutput(raw, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.StoryExecution) != "" || strings.TrimSpace(out.StoryReflection) != "" || strings.TrimSpace(out.StoryMeaning) != "" {
		t.Fatalf("expected empty secondary beats, got exec=%q refl=%q mean=%q", out.StoryExecution, out.StoryReflection, out.StoryMeaning)
	}
	if strings.TrimSpace(out.Opening) != strings.TrimSpace(out.StoryHook) {
		t.Fatalf("opening %q want hook %q", out.Opening, out.StoryHook)
	}
}

func TestParseModelOutput_LegacyStoryField(t *testing.T) {
	t.Parallel()
	// Local models sometimes emit {"title","story"} instead of opening / storyHook beats.
	story := "This week threaded concrete work across acme/repo and acme/web with several substantive fixes, reviews, and follow-on commits that kept scope shippable."
	payload := map[string]any{
		"title": "Legacy shape", "story": story,
		"topProjects": []any{}, "keyMoments": []any{}, "problemsSolved": []any{}, "frictionPoints": []any{},
		"learnings": []any{}, "performanceReviewNotes": []any{}, "nextChapter": []any{}, "themes": []any{},
	}
	rawBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	out, _, _, err := parseModelOutput(string(rawBytes), true, false)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Join(trimParagraphList(out.StoryParagraphs), " ")
	if !strings.Contains(body, "acme/repo") {
		t.Fatalf("storyParagraphs not built from story: %q", out.StoryParagraphs)
	}
}

func TestParseModelOutput_StoryHookOnlyCanonicalBody(t *testing.T) {
	t.Parallel()
	raw := `{"title":"Thin beats","storyType":"focused_chapter","storyHook":"We focused on acme/api retries while acme/web chased validation gaps the tests finally caught.","topProjects":[],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[]}`
	out, _, _, err := parseModelOutput(raw, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trimParagraphList(out.StoryParagraphs)) == 0 {
		t.Fatal("expected storyParagraphs from storyHook fallback")
	}
	if !strings.Contains(strings.Join(out.StoryParagraphs, " "), "acme/api") {
		t.Fatalf("storyParagraphs: %#v", out.StoryParagraphs)
	}
}

func TestFinalStoryDraftFromMap_JSONRoundTrip(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"title": "T", "subtitle": "St", "summary": "S", "opening": "O",
		"keyMoments": []interface{}{},
	}
	b, _ := json.Marshal(m)
	var decoded map[string]interface{}
	_ = json.Unmarshal(b, &decoded)
	out := finalStoryDraftFromMap(decoded)
	if out.Subtitle != "St" {
		t.Fatalf("got subtitle %#v", out.Subtitle)
	}
}

func TestFinalStoryDraftFromMap_whatChangedHowYouThinkMergesIntoLearnings(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"title": "T", "opening": "First sentence about work. Second sentence with r/a detail.",
		"learnings":              []interface{}{"Existing reflection grounded in the work."},
		"whatChangedHowYouThink": []interface{}{"Second angle that should append when learnings already exist."},
		"keyMoments":             []interface{}{},
		"problemsSolved":         []interface{}{},
		"frictionPoints":         []interface{}{},
		"performanceReviewNotes": []interface{}{},
		"nextChapter":            []interface{}{},
		"topProjects":            []interface{}{},
	}
	out := finalStoryDraftFromMap(m)
	if len(out.Learnings) != 2 {
		t.Fatalf("expected merged learnings, got %#v", out.Learnings)
	}
}
