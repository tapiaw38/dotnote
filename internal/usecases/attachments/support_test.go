package attachments

import (
	"strings"
	"testing"
)

func TestAttachmentSaveURIAndFilenameValidation(t *testing.T) {
	id := strings.Repeat("a", 64) + ".pdf"
	if parseAttachmentURI("dotnote-asset:"+id) != id {
		t.Fatal("valid attachment URI rejected")
	}
	for _, uri := range []string{"", id, "dotnote-asset:../escape", "dotnote-asset:" + strings.Repeat("g", 64) + ".pdf"} {
		if parseAttachmentURI(uri) != "" {
			t.Fatalf("accepted %q", uri)
		}
	}
	if got := safeAttachmentName("../../Report<1>.pdf"); got != "Report-1-.pdf" {
		t.Fatalf("safe filename=%q", got)
	}
	if got := safeAttachmentName("\\\\host\\file.txt"); strings.Contains(got, "\\") || strings.Contains(got, "/") {
		t.Fatalf("path leaked in filename %q", got)
	}
}
