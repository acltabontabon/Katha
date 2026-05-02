package quality

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func testClosingMaterial() (domain.MaterialThread, []domain.MaterialFragment) {
	thread := domain.MaterialThread{
		Label:   "Katha",
		Summary: "Local writer setup wizard and Ollama path with SFTP and date range cleanup.",
	}
	frags := []domain.MaterialFragment{{
		Source:  "acme/katha",
		Label:   "Katha",
		Details: []string{"setup wizard", "Ollama", "SFTP", "date range", "LocalStack", "encryptor"},
	}}
	return thread, frags
}

func TestValidateClosingLine_tableReject(t *testing.T) {
	thread, frags := testClosingMaterial()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Now(), To: time.Now().Add(6 * 24 * time.Hour)}
	cf := &domain.ChapterCarryForward{Version: domain.CarryForwardVersionV2, OneSentence: "A different panoramic sentence about the week and Katha work."}

	cases := []struct {
		name string
		line string
	}{
		{"quiet_promise", "Katha's setup felt like a quiet promise and I kept returning to the same questions about flow."},
		{"felt_real", "Katha's setup wizard felt real in the moment but I still could not trust the first run path yet today."},
		{"paths_puzzles_quiet", "The month was a mix of paths, puzzles, and quiet shaping across Katha and the setup wizard work I kept doing."},
		{"began_take_shape", "The tools began to take shape once I touched Katha and the setup wizard again this whole week really."},
		{"foundation_laid", "The foundation was laid for Katha when I wired the setup wizard and Ollama paths more clearly this week."},
		{"progress_across", "Progress was made across projects including Katha and the setup wizard work I cared about most this week."},
		{"fake_depth_no_hinge", "The work was about Katha setup and the wizard edges while I kept chasing clarity without a real hinge phrase here."},
		{"stopped_being_puzzle", "The wizard stopped being a puzzle and started feeling like a path George could follow."},
		{"stopped_being_path_someone", "Katha's setup wizard stopped being a puzzle and started feeling like a path someone could follow."},
		{"mattered_trusted", "The setup wizard mattered because it made Katha feel like something that could be trusted."},
		{"pieces_fit", "The pieces started to fit together for Katha and the setup wizard during this whole week."},
		{"real_work_not_steps", "The real work was not adding steps — it was removing the places where setup could lose the user on the Katha path."},
		{"only_works_when", "The local writer only works when the setup wizard is honest about what comes next in Katha and Ollama."},
		{"understood_once", "I understood Katha's setup better once the wizard stopped pretending Ollama was simple."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := domain.ChapterNarrative{
				Title:       "Different title about seams",
				OpeningLine: "I opened the week expecting noise and found a few sharp threads instead.",
				ClosingLine: ptr(tc.line),
				CarryForward: cf,
			}
			iss := validateClosingLine(ch, thread, frags, nil, tr, "chapter")
			if len(iss) == 0 {
				t.Fatalf("expected rejection, got none for line: %s", tc.line)
			}
		})
	}
}

func TestValidateClosingLine_tableAccept(t *testing.T) {
	thread, frags := testClosingMaterial()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Now(), To: time.Now().Add(6 * 24 * time.Hour)}
	cf := &domain.ChapterCarryForward{Version: domain.CarryForwardVersionV2, OneSentence: "A different panoramic sentence about the week and Katha work."}

	cases := []struct {
		name string
		line string
	}{
		{"setup_part_of_product", "Setup is part of the product, not the chore before the product, and the Katha wizard kept proving that."},
		{"wizard_front_door", "The Katha wizard was not extra polish; it was the front door for first-time Ollama users."},
		{"readme_survive", "If Katha's setup needs a README to survive, the local writer is not guiding the user enough yet."},
		{"less_magic", "The Katha setup wizard needed less magic and more common sense around Ollama defaults."},
		{"local_writer_magical", "The local writer only feels magical after Katha's setup path stops leaking confusion about Ollama."},
		{"sftp_keys", "The SFTP path in Katha became clearer once I stopped treating key management like an afterthought."},
		{"date_range_branches", "Katha's date range logic needed fewer clever branches and more obvious behavior across the chapter view."},
		{"date_range_cleanup", "The date range cleanup was less about dates and more about stopping old paths from confusing the story in Katha this week."},
		{"encryptor_sftp", "The encryptor started to make sense once the SFTP path had a place to land inside Katha and the setup wizard flow."},
		{"became_useful_when", "Katha's setup became useful when the wizard stopped assuming the user knew what came next in the Ollama flow."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := domain.ChapterNarrative{
				Title:       "Different title about seams",
				OpeningLine: "I opened the week expecting noise and found a few sharp threads instead.",
				ClosingLine: ptr(tc.line),
				CarryForward: cf,
			}
			iss := validateClosingLine(ch, thread, frags, nil, tr, "chapter")
			if len(iss) > 0 {
				t.Fatalf("expected accept, got issues %v for line: %s", iss, tc.line)
			}
		})
	}
}

func TestValidateClosingLine_fieldNote_takeawayTooSimilar(t *testing.T) {
	thread, frags := testClosingMaterial()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Now(), To: time.Now().Add(48 * time.Hour)}
	takeaway := "I tightened the Katha setup wizard so Ollama felt less mysterious after each pass through the flow."
	line := strings.Join([]string{
		"I tightened the Katha setup wizard so Ollama felt less mysterious after each pass through the flow",
		"and the boring edges finally started to explain themselves to me clearly today.",
	}, " ")
	ch := domain.ChapterNarrative{
		Title:       "Wizard edges",
		OpeningLine: "I started with small fixes and kept finding larger seams.",
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version:  domain.CarryForwardVersionV2,
			Takeaway: takeaway,
		},
	}
	iss := validateClosingLine(ch, thread, frags, nil, tr, "field_note")
	if len(iss) == 0 {
		t.Fatal("expected rejection for closing too similar to takeaway")
	}
}

func TestValidateClosingLine_monthlyArc_allowsTheMonth(t *testing.T) {
	thread, frags := testClosingMaterial()
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	tr := domain.TimeRange{Preset: domain.RangeMonthly, From: from, To: to}
	line := "The month was less about new features and more about making the first run harder to break for Katha setup and Ollama paths."
	ch := domain.ChapterNarrative{
		Title:       "First run hardened",
		OpeningLine: "April kept pulling me back into setup and writer edges.",
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version:     domain.CarryForwardVersionV2,
			OneSentence: "April circled setup and writer edges across repos with a steadier first run story.",
		},
	}
	iss := validateClosingLine(ch, thread, frags, nil, tr, "monthly_arc")
	for _, msg := range iss {
		if strings.Contains(msg, "monthly framing") {
			t.Fatalf("unexpected monthly rejection in monthly_arc: %v", iss)
		}
	}
}
