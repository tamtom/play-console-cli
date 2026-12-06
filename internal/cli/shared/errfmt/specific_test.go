package errfmt

import (
	"fmt"
	"strings"
	"testing"

	"google.golang.org/api/googleapi"
)

func TestClassifyUsesMessageSpecificHints(t *testing.T) {
	cases := []struct {
		name     string
		code     int
		message  string
		wantHint string
		notHint  string
	}{
		{"unsigned bundle", 403, "All uploaded bundles must be signed.", "gplay android signing verify", "service account"},
		{"release notes too long", 403, "The release created has notes in language en-US with length 516, which is too long (max: 500).", "500", "service account"},
		{"edit deleted", 400, "This Edit has been deleted.", "gplay edits create", "flag values"},
		{"edit expired", 400, "This edit has expired, please create a new Edit.", "gplay edits create", "flag values"},
		{"edit committed", 400, "This edit has already been successfully committed, please create a new Edit.", "gplay edits create", "flag values"},
		{"auto review app", 400, "Changes are sent for review automatically. The query parameter changesNotSentForReview must not be set.", "without --changes-not-sent-for-review", "flag values"},
		{"manual review app", 400, "Changes cannot be sent for review automatically. Please set the query parameter changesNotSentForReview to true.", "with --changes-not-sent-for-review", "flag values"},
		{"deobfuscation locked", 400, "The App Bundle with version code 14 is added previously - the Deobfuscation File can't be modified.", "new version code", "flag values"},
		{"missing bucket", 404, "The specified bucket does not exist.", "Copy Cloud Storage URI", "package name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := fmt.Errorf("op: %w", &googleapi.Error{Code: tc.code, Message: tc.message})
			c := Classify(err)
			if !strings.Contains(c.Hint, tc.wantHint) || strings.Contains(c.Hint, tc.notHint) {
				t.Fatalf("hint = %q; want %q and not %q", c.Hint, tc.wantHint, tc.notHint)
			}
		})
	}
}

func TestFormatStderrDoesNotStackAGenericHintOnAnExistingHint(t *testing.T) {
	gerr := &googleapi.Error{Code: 400, Message: "bad thing"}
	err := fmt.Errorf("upload failed: %w\n\nHint: Check request parameters and file type.", gerr)
	out := FormatStderr(err)
	if strings.Count(out, "Hint:") != 1 {
		t.Fatalf("want one hint, got:\n%s", out)
	}
}

func TestFormatStderrReplacesAGenericHintWithASpecificHint(t *testing.T) {
	gerr := &googleapi.Error{Code: 403, Message: "All uploaded bundles must be signed."}
	err := fmt.Errorf("upload bundle: %w\n\nHint: Check that the account has access to the app.", gerr)
	out := FormatStderr(err)
	if !strings.Contains(out, "gplay android signing verify") {
		t.Fatalf("specific hint missing:\n%s", out)
	}
}
