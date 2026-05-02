package generation

import "regexp"

// carryForwardIdentifierFixes corrects common mangled product/identifier spellings
// in carry-forward text. Conservative: casing/spacing only, no paraphrasing.
var carryForwardIdentifierFixes = []struct {
	re  *regexp.Regexp
	rep string
}{
	{regexp.MustCompile(`(?i)writing\s*tone\s*type`), "WritingToneType"},
	{regexp.MustCompile(`(?i)writingtone\s+type`), "WritingToneType"},
	{regexp.MustCompile(`(?i)writingtonetype`), "WritingToneType"},
	{regexp.MustCompile(`(?i)time\s*range\s*tabs?`), "TimeRangeTabs"},
	{regexp.MustCompile(`(?i)timerangetabs`), "TimeRangeTabs"},
	{regexp.MustCompile(`(?i)\blocalstack\b`), "LocalStack"},
	{regexp.MustCompile(`(?i)\bgithub\b`), "GitHub"},
	{regexp.MustCompile(`(?i)\bgitlab\b`), "GitLab"},
	{regexp.MustCompile(`(?i)\bollama\b`), "Ollama"},
	{regexp.MustCompile(`(?i)\bsftp\b`), "SFTP"},
	{regexp.MustCompile(`(?i)\bs3\b`), "S3"},
	{regexp.MustCompile(`(?i)\bjson\b`), "JSON"},
	{regexp.MustCompile(`(?i)\bkatha\b`), "Katha"},
}

func NormalizeCarryForwardIdentifiers(s string) string {
	out := s
	for _, fix := range carryForwardIdentifierFixes {
		out = fix.re.ReplaceAllString(out, fix.rep)
	}
	return out
}
