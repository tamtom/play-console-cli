package androidtools

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tamtom/play-console-cli/internal/localexec"
)

const selfSignedJarsignerOutput = `
jar verified.

Warning: 
This jar contains entries whose certificate chain is invalid. Reason: PKIX path building failed
This jar contains entries whose signer certificate is self-signed.
This jar contains signatures that do not include a timestamp.

Re-run with the -verbose and -certs options for more details.
`

const keytoolPrintcertOutput = `Signer #1:

Certificate #1:
Owner: CN=Test Upload, O=Example
Issuer: CN=Test Upload, O=Example
Serial number: efcdaca3a44fbd15
Certificate fingerprints:
	 SHA1: B9:5B:13:27:FF:3C:E1:B8:DC:F5:44:B9:D6:C3:18:B9:C5:BD:AB:19
	 SHA256: A9:2F:59:2F:A2:DF:09:54:C4:39:1C:E8:0C:A2:18:8F:83:F3:6E:D7:5F:61:A4:56:1C:02:7F:FC:15:74:63:83
Signature algorithm name: SHA256withRSA
`

func aabSigningFixture(t *testing.T, jarsignerOut string) (context.Context, string, *[]localexec.Request) {
	t.Helper()
	preserveLookup(t)
	lookupExecutable = func(name string) (string, error) { return "/tools/" + name, nil }
	artifact := filepath.Join(t.TempDir(), "app.aab")
	if err := os.WriteFile(artifact, []byte("aab"), 0o644); err != nil {
		t.Fatal(err)
	}
	var requests []localexec.Request
	ctx := localexec.ContextWithRunner(context.Background(), localexec.RunnerFunc(func(_ context.Context, got localexec.Request) error {
		requests = append(requests, got)
		switch filepath.Base(got.Executable) {
		case "jarsigner":
			_, _ = io.WriteString(got.Stdout, jarsignerOut)
		case "keytool":
			_, _ = io.WriteString(got.Stdout, keytoolPrintcertOutput)
		}
		return nil
	}))
	return ctx, artifact, &requests
}

func TestVerifySignatureRejectsUnsignedAAB(t *testing.T) {
	ctx, artifact, _ := aabSigningFixture(t, "\nno manifest.\n\njar is unsigned.\n")
	result, err := verifySignature(ctx, artifact)
	if err == nil {
		t.Fatalf("unsigned AAB verified: %#v", result)
	}
	if !strings.Contains(err.Error(), "not signed") {
		t.Fatalf("error = %v", err)
	}
}

func TestVerifySignatureRejectsAABWithUnsignedEntries(t *testing.T) {
	out := "\njar verified.\n\nWarning: \nThis jar contains unsigned entries which have not been integrity-checked. \n"
	ctx, artifact, _ := aabSigningFixture(t, out)
	if _, err := verifySignature(ctx, artifact); err == nil || !strings.Contains(err.Error(), "unsigned entries") {
		t.Fatalf("err = %v", err)
	}
}

func TestVerifySignatureAcceptsSelfSignedUploadKey(t *testing.T) {
	ctx, artifact, requests := aabSigningFixture(t, selfSignedJarsignerOutput)
	result, err := verifySignature(ctx, artifact)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Verified || result.Mode != "verified" {
		t.Fatalf("result = %#v", result)
	}
	if slices.Contains((*requests)[0].Args, "-strict") {
		t.Fatalf("jarsigner must not run with -strict, args = %v", (*requests)[0].Args)
	}
	if result.SignerOwner != "CN=Test Upload, O=Example" {
		t.Fatalf("signer owner = %q", result.SignerOwner)
	}
	want := "A9:2F:59:2F:A2:DF:09:54:C4:39:1C:E8:0C:A2:18:8F:83:F3:6E:D7:5F:61:A4:56:1C:02:7F:FC:15:74:63:83"
	if result.SignerSHA256 != want {
		t.Fatalf("signer sha256 = %q", result.SignerSHA256)
	}
}

func TestVerifySignatureForcesEnglishJavaOutput(t *testing.T) {
	ctx, artifact, requests := aabSigningFixture(t, selfSignedJarsignerOutput)
	if _, err := verifySignature(ctx, artifact); err != nil {
		t.Fatal(err)
	}
	if len(*requests) != 2 {
		t.Fatalf("want jarsigner and keytool, got %d requests", len(*requests))
	}
	for _, request := range *requests {
		if !slices.Contains(request.Args, "-J-Duser.language=en") || !slices.Contains(request.Args, "-J-Duser.country=US") {
			t.Fatalf("%s must run with an English locale, args = %v", request.Executable, request.Args)
		}
	}
}
