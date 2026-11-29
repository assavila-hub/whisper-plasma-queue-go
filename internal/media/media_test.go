package media

import "testing"

func TestFormatSubtitleTimeOverflow(t *testing.T) {
	if got := FormatSubtitleTime(12.9996, ","); got != "00:00:13,000" {
		t.Fatalf("expected 00:00:13,000, got %s", got)
	}
	if got := FormatSubtitleTime(12.9996, "."); got != "00:00:13.000" {
		t.Fatalf("expected 00:00:13.000, got %s", got)
	}
}

func TestSplitSubtitleCues(t *testing.T) {
	text := "This is a long subtitle sentence that must be wrapped across multiple cues respecting forty two chars and two lines"
	cues := SplitSubtitleCues(text, 0, 10, 42, 2)
	if len(cues) < 2 {
		t.Fatalf("expected multiple cues, got %d", len(cues))
	}
	if cues[0].Start != 0 || cues[len(cues)-1].End != 10 {
		t.Fatalf("expected cues to span 0..10, got %v..%v", cues[0].Start, cues[len(cues)-1].End)
	}
}
