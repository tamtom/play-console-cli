package errfmt

import (
	"errors"
	"strings"

	"google.golang.org/api/googleapi"
)

// specificHint maps a known Google API error message to a hint that names the
// real cause. The generic hint for the status code is often wrong: Play
// returns 403 for an unsigned bundle and for release notes that are too long.
type specificHint struct {
	contains []string
	category Category
	hint     string
}

var specificHints = []specificHint{
	{
		contains: []string{"All uploaded bundles must be signed"},
		category: CategoryGeneric,
		hint:     "The bundle is not signed. Sign it with the upload key, then check it with `gplay android signing verify --file <app.aab>`.",
	},
	{
		contains: []string{"which is too long (max:"},
		category: CategoryGeneric,
		hint:     "Shorten the text to the maximum length in the message. Release notes allow 500 characters for each language.",
	},
	{
		contains: []string{"This Edit has been deleted", "This edit has expired", "has already been successfully committed"},
		category: CategoryConflict,
		hint:     "The edit is closed. Create a new edit with `gplay edits create`, then apply the changes again. Play closes an edit when it expires, when you commit it, or when a new edit is created for the same app.",
	},
	{
		contains: []string{"changesNotSentForReview must not be set"},
		category: CategoryGeneric,
		hint:     "This app sends changes for review automatically. Run the command again without --changes-not-sent-for-review.",
	},
	{
		contains: []string{"set the query parameter changesNotSentForReview to true"},
		category: CategoryGeneric,
		hint:     "Play cannot send these changes for review automatically. Run the command again with --changes-not-sent-for-review, then send the changes for review in Play Console.",
	},
	{
		contains: []string{"the Deobfuscation File can't be modified"},
		category: CategoryGeneric,
		hint:     "Play keeps the first deobfuscation file of a version code. You cannot replace it. Upload the mapping file with the bundle of a new version code.",
	},
	{
		contains: []string{"The specified bucket does not exist"},
		category: CategoryNotFound,
		hint:     "Copy the exact bucket ID from Play Console > Download reports > Copy Cloud Storage URI.",
	},
}

// SpecificHint returns a hint for a known Google API error message.
func SpecificHint(err error) (string, Category, bool) {
	var gerr *googleapi.Error
	if !errors.As(err, &gerr) {
		return "", "", false
	}
	text := gerr.Message + "\n" + gerr.Body
	for _, h := range specificHints {
		for _, needle := range h.contains {
			if strings.Contains(text, needle) {
				return h.hint, h.category, true
			}
		}
	}
	return "", "", false
}
