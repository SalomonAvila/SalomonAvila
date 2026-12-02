package readme

import (
	"strings"
	"testing"
)

func TestReplaceSection(t *testing.T) {
	in := "# Header\n<!-- START:memtop -->\nold\n<!-- END:memtop -->\nFooter\n"
	out, err := ReplaceSection(in, "memtop", "new content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "# Header\n<!-- START:memtop -->\nnew content\n<!-- END:memtop -->\nFooter\n"
	if out != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}

	if _, err := ReplaceSection(in, "missing", "x"); err == nil || !strings.Contains(err.Error(), "missing start marker") {
		t.Fatalf("expected missing marker error, got %v", err)
	}
}
