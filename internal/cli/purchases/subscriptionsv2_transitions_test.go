package purchases

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/peterbourgon/ff/v3/ffcli"

	"github.com/tamtom/play-console-cli/internal/cli/shared"
	"github.com/tamtom/play-console-cli/internal/playclient"
)

type recordedRequest struct {
	method string
	path   string
	body   map[string]any
}

// fakeV2Server records each request and answers with response.
func fakeV2Server(t *testing.T, response string) (context.Context, *[]recordedRequest) {
	t.Helper()
	var requests []recordedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		requests = append(requests, recordedRequest{method: r.Method, path: r.URL.Path, body: body})
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(server.Close)
	ctx := playclient.ContextWithServiceFactory(context.Background(), func(ctx context.Context) (*playclient.Service, error) {
		return playclient.NewServiceWithClient(ctx, server.Client(), server.URL+"/")
	})
	return ctx, &requests
}

const v2TokenPath = "/androidpublisher/v3/applications/com.example.app/purchases/subscriptionsv2/tokens/tok-1"

func runV2(t *testing.T, ctx context.Context, cmd *ffcli.Command, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := cmd.ParseAndRun(shared.ContextWithIO(ctx, &out, io.Discard), args)
	return out.String(), err
}

func TestActivateOfferTargetingSendsTheOffer(t *testing.T) {
	ctx, requests := fakeV2Server(t, `{}`)
	out, err := runV2(t, ctx, SubscriptionsV2ActivateOfferTargetingCommand(),
		"--package", "com.example.app", "--token", "tok-1", "--offer-id", "winback-50")
	if err != nil {
		t.Fatal(err)
	}
	if len(*requests) != 1 {
		t.Fatalf("requests = %d", len(*requests))
	}
	got := (*requests)[0]
	if got.method != http.MethodPost || got.path != v2TokenPath+":activateOfferTargeting" || got.body["offerId"] != "winback-50" {
		t.Fatalf("request = %+v", got)
	}
	if !strings.Contains(out, `"activated":true`) || !strings.Contains(out, `"offerId":"winback-50"`) {
		t.Fatalf("output = %s", out)
	}
}

func TestDeactivateOfferTargetingSendsTheOffer(t *testing.T) {
	ctx, requests := fakeV2Server(t, `{}`)
	out, err := runV2(t, ctx, SubscriptionsV2DeactivateOfferTargetingCommand(),
		"--package", "com.example.app", "--token", "tok-1", "--offer-id", "winback-50")
	if err != nil {
		t.Fatal(err)
	}
	got := (*requests)[0]
	if got.path != v2TokenPath+":deactivateOfferTargeting" || got.body["offerId"] != "winback-50" {
		t.Fatalf("request = %+v", got)
	}
	if !strings.Contains(out, `"deactivated":true`) {
		t.Fatalf("output = %s", out)
	}
}

func TestOfferTargetingRequiresTheFlagsBeforeARequest(t *testing.T) {
	for _, makeCommand := range []func() *ffcli.Command{SubscriptionsV2ActivateOfferTargetingCommand, SubscriptionsV2DeactivateOfferTargetingCommand} {
		for _, tc := range []struct {
			args []string
			want string
		}{
			{[]string{"--package", "com.example.app", "--offer-id", "x"}, "--token is required"},
			{[]string{"--package", "com.example.app", "--token", "tok-1"}, "--offer-id is required"},
		} {
			ctx, requests := fakeV2Server(t, `{}`)
			_, err := runV2(t, ctx, makeCommand(), tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(*requests) != 0 {
				t.Fatalf("args=%v err=%v requests=%d", tc.args, err, len(*requests))
			}
		}
	}
}

func TestSchedulePlanTransitionTentative(t *testing.T) {
	ctx, requests := fakeV2Server(t, `{"planTransitionDetails":{"productId":"premium","basePlanId":"yearly"}}`)
	out, err := runV2(t, ctx, SubscriptionsV2SchedulePlanTransitionCommand(),
		"--package", "com.example.app", "--token", "tok-1", "--product-id", "premium",
		"--earliest-time", "2027-01-15T00:00:00Z", "--mode", "tentative", "--etag", "etag-7")
	if err != nil {
		t.Fatal(err)
	}
	got := (*requests)[0]
	if got.path != v2TokenPath+":schedulePlanTransition" {
		t.Fatalf("path = %s", got.path)
	}
	if got.body["productId"] != "premium" || got.body["earliestTransitionEffectiveTime"] != "2027-01-15T00:00:00Z" || got.body["etag"] != "etag-7" {
		t.Fatalf("body = %v", got.body)
	}
	if _, ok := got.body["tentativeTransition"]; !ok {
		t.Fatalf("body must carry tentativeTransition: %v", got.body)
	}
	if _, ok := got.body["definiteTransition"]; ok {
		t.Fatalf("body must not carry definiteTransition: %v", got.body)
	}
	if !strings.Contains(out, `"basePlanId":"yearly"`) {
		t.Fatalf("output = %s", out)
	}
}

func TestSchedulePlanTransitionDefiniteNeedsConfirm(t *testing.T) {
	args := []string{
		"--package", "com.example.app", "--token", "tok-1", "--product-id", "premium",
		"--earliest-time", "2027-01-15T00:00:00Z", "--mode", "definite",
	}
	ctx, requests := fakeV2Server(t, `{}`)
	if _, err := runV2(t, ctx, SubscriptionsV2SchedulePlanTransitionCommand(), args...); err == nil ||
		!strings.Contains(err.Error(), "--confirm") || len(*requests) != 0 {
		t.Fatalf("err=%v requests=%d", err, len(*requests))
	}
	if _, err := runV2(t, ctx, SubscriptionsV2SchedulePlanTransitionCommand(), append(args, "--confirm")...); err != nil {
		t.Fatal(err)
	}
	if _, ok := (*requests)[0].body["definiteTransition"]; !ok {
		t.Fatalf("body must carry definiteTransition: %v", (*requests)[0].body)
	}
}

func TestSchedulePlanTransitionValidatesBeforeARequest(t *testing.T) {
	base := []string{"--package", "com.example.app", "--token", "tok-1"}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--earliest-time", "2027-01-15T00:00:00Z", "--mode", "tentative"}, "--product-id is required"},
		{[]string{"--product-id", "premium", "--mode", "tentative"}, "--earliest-time is required"},
		{[]string{"--product-id", "premium", "--earliest-time", "2027-01-15", "--mode", "tentative"}, "RFC 3339"},
		{[]string{"--product-id", "premium", "--earliest-time", "2027-01-15T00:00:00Z"}, "--mode must be"},
		{[]string{"--product-id", "premium", "--earliest-time", "2027-01-15T00:00:00Z", "--mode", "soon"}, "--mode must be"},
	} {
		ctx, requests := fakeV2Server(t, `{}`)
		_, err := runV2(t, ctx, SubscriptionsV2SchedulePlanTransitionCommand(), append(base, tc.args...)...)
		if err == nil || !strings.Contains(err.Error(), tc.want) || len(*requests) != 0 {
			t.Fatalf("args=%v err=%v requests=%d", tc.args, err, len(*requests))
		}
	}
}

func TestCancelPlanTransitionSendsTheProduct(t *testing.T) {
	ctx, requests := fakeV2Server(t, `{}`)
	out, err := runV2(t, ctx, SubscriptionsV2CancelPlanTransitionCommand(),
		"--package", "com.example.app", "--token", "tok-1", "--product-id", "premium", "--etag", "etag-7")
	if err != nil {
		t.Fatal(err)
	}
	got := (*requests)[0]
	if got.path != v2TokenPath+":cancelPlanTransition" || got.body["productId"] != "premium" || got.body["etag"] != "etag-7" {
		t.Fatalf("request = %+v", got)
	}
	if !strings.Contains(out, `"canceled":true`) {
		t.Fatalf("output = %s", out)
	}
}

func TestSubscriptionsV2ListsTheNewCommands(t *testing.T) {
	names := map[string]bool{}
	for _, sub := range SubscriptionsV2Command().Subcommands {
		names[sub.Name] = true
	}
	for _, want := range []string{"activate-offer-targeting", "deactivate-offer-targeting", "schedule-plan-transition", "cancel-plan-transition"} {
		if !names[want] {
			t.Fatalf("subscriptionsv2 is missing %s", want)
		}
	}
}
