package purchases

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/peterbourgon/ff/v3/ffcli"
	"google.golang.org/api/androidpublisher/v3"

	"github.com/tamtom/play-console-cli/internal/cli/shared"
	"github.com/tamtom/play-console-cli/internal/playclient"
)

// v2TokenTarget resolves the service and package for a command that acts on
// one subscription purchase token.
func v2TokenTarget(ctx context.Context, packageName, token string) (*playclient.Service, string, error) {
	if strings.TrimSpace(token) == "" {
		return nil, "", fmt.Errorf("--token is required")
	}
	service, err := newPlayService(ctx)
	if err != nil {
		return nil, "", err
	}
	pkg := shared.ResolvePackageName(packageName, service.Cfg)
	if strings.TrimSpace(pkg) == "" {
		return nil, "", fmt.Errorf("--package is required")
	}
	return service, pkg, nil
}

// SubscriptionsV2ActivateOfferTargetingCommand activates targeting for an
// offer on a subscription purchase.
func SubscriptionsV2ActivateOfferTargetingCommand() *ffcli.Command {
	return offerTargetingCommand(true)
}

// SubscriptionsV2DeactivateOfferTargetingCommand deactivates targeting for an
// offer on a subscription purchase.
func SubscriptionsV2DeactivateOfferTargetingCommand() *ffcli.Command {
	return offerTargetingCommand(false)
}

func offerTargetingCommand(activate bool) *ffcli.Command {
	name, verb, field := "deactivate-offer-targeting", "Deactivate", "deactivated"
	if activate {
		name, verb, field = "activate-offer-targeting", "Activate", "activated"
	}
	fs := flag.NewFlagSet("purchases subscriptionsv2 "+name, flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	token := fs.String("token", "", "Purchase token")
	offerID := fs.String("offer-id", "", "Discounted offer ID of the base item to target")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       name,
		ShortUsage: "gplay purchases subscriptionsv2 " + name + " --package <name> --token <token> --offer-id <id>",
		ShortHelp:  verb + " targeting for an offer on a subscription purchase (v2 API).",
		LongHelp: verb + ` targeting for a specific discounted offer of the base item of a
subscription purchase. This calls purchases.subscriptionsv2.` + strings.ToLower(strings.ReplaceAll(name, "-", "")) + `.`,
		FlagSet:   fs,
		UsageFunc: shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			offer := strings.TrimSpace(*offerID)
			if strings.TrimSpace(*token) == "" {
				return fmt.Errorf("--token is required")
			}
			if offer == "" {
				return fmt.Errorf("--offer-id is required")
			}
			service, pkg, err := v2TokenTarget(ctx, *packageName, *token)
			if err != nil {
				return err
			}
			ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
			defer cancel()

			if activate {
				_, err = service.API.Purchases.Subscriptionsv2.Activateoffertargeting(pkg, *token,
					&androidpublisher.ActivateOfferTargetingRequest{OfferId: offer}).Context(ctx).Do()
			} else {
				_, err = service.API.Purchases.Subscriptionsv2.Deactivateoffertargeting(pkg, *token,
					&androidpublisher.DeactivateOfferTargetingRequest{OfferId: offer}).Context(ctx).Do()
			}
			if err != nil {
				return shared.WrapGoogleAPIError(strings.ToLower(verb)+" offer targeting", err)
			}
			result := map[string]any{field: true, "token": *token, "offerId": offer}
			return shared.PrintOutputContext(ctx, result, *outputFlag, *pretty)
		},
	}
}

// SubscriptionsV2SchedulePlanTransitionCommand schedules a plan transition
// for a subscription purchase.
func SubscriptionsV2SchedulePlanTransitionCommand() *ffcli.Command {
	fs := flag.NewFlagSet("purchases subscriptionsv2 schedule-plan-transition", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	token := fs.String("token", "", "Purchase token")
	productID := fs.String("product-id", "", "Subscription product ID to schedule the transition for (for example premium_plan)")
	earliest := fs.String("earliest-time", "", "Earliest time the transition can take effect, RFC 3339 (for example 2027-01-15T00:00:00Z); it happens at the first renewal on or after this time")
	mode := fs.String("mode", "", "Transition mode: tentative (can be canceled) or definite (cannot be canceled; needs --confirm)")
	etag := fs.String("etag", "", "Optional etag from purchases subscriptionsv2 get; the call fails if the subscription changed")
	confirm := fs.Bool("confirm", false, "Confirm a definite transition, which cannot be canceled")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "schedule-plan-transition",
		ShortUsage: "gplay purchases subscriptionsv2 schedule-plan-transition --package <name> --token <token> --product-id <id> --earliest-time <rfc3339> --mode tentative|definite [--etag <etag>] [--confirm]",
		ShortHelp:  "Schedule a plan transition for a subscription purchase (v2 API).",
		LongHelp: `Schedule a plan transition for a subscription purchase.

The transition takes effect at the first renewal on or after --earliest-time.
A tentative transition can be canceled with cancel-plan-transition. A definite
transition cannot be canceled, so it needs --confirm.

The response contains planTransitionDetails: the product, base plan, and offer
that the subscription moves to.

Example:
  gplay purchases subscriptionsv2 schedule-plan-transition --package com.example.app \
    --token <token> --product-id premium_plan --earliest-time 2027-01-15T00:00:00Z \
    --mode tentative --etag <etag>`,
		FlagSet:   fs,
		UsageFunc: shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			req := androidpublisher.SchedulePlanTransitionRequest{
				ProductId: strings.TrimSpace(*productID),
				Etag:      strings.TrimSpace(*etag),
			}
			if strings.TrimSpace(*token) == "" {
				return fmt.Errorf("--token is required")
			}
			if req.ProductId == "" {
				return fmt.Errorf("--product-id is required")
			}
			if strings.TrimSpace(*earliest) == "" {
				return fmt.Errorf("--earliest-time is required")
			}
			when, err := time.Parse(time.RFC3339, strings.TrimSpace(*earliest))
			if err != nil {
				return fmt.Errorf("--earliest-time must be an RFC 3339 time, for example 2027-01-15T00:00:00Z: %w", err)
			}
			req.EarliestTransitionEffectiveTime = when.UTC().Format(time.RFC3339Nano)
			switch strings.ToLower(strings.TrimSpace(*mode)) {
			case "tentative":
				req.TentativeTransition = &androidpublisher.TentativeTransition{}
			case "definite":
				if !*confirm {
					return fmt.Errorf("--confirm is required for a definite transition, because it cannot be canceled")
				}
				req.DefiniteTransition = &androidpublisher.DefiniteTransition{}
			default:
				return fmt.Errorf("--mode must be tentative or definite")
			}
			service, pkg, err := v2TokenTarget(ctx, *packageName, *token)
			if err != nil {
				return err
			}
			ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
			defer cancel()

			resp, err := service.API.Purchases.Subscriptionsv2.Scheduleplantransition(pkg, *token, &req).Context(ctx).Do()
			if err != nil {
				return shared.WrapGoogleAPIError("schedule plan transition", err)
			}
			return shared.PrintOutputContext(ctx, resp, *outputFlag, *pretty)
		},
	}
}

// SubscriptionsV2CancelPlanTransitionCommand cancels a pending plan
// transition for a subscription purchase.
func SubscriptionsV2CancelPlanTransitionCommand() *ffcli.Command {
	fs := flag.NewFlagSet("purchases subscriptionsv2 cancel-plan-transition", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	token := fs.String("token", "", "Purchase token")
	productID := fs.String("product-id", "", "Subscription product ID with the pending transition")
	etag := fs.String("etag", "", "Optional etag from purchases subscriptionsv2 get; the call fails if the subscription changed")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "cancel-plan-transition",
		ShortUsage: "gplay purchases subscriptionsv2 cancel-plan-transition --package <name> --token <token> --product-id <id> [--etag <etag>]",
		ShortHelp:  "Cancel a pending plan transition for a subscription purchase (v2 API).",
		LongHelp: `Cancel a pending plan transition for a subscription purchase.

Only a tentative transition can be canceled. The subscription itself stays
active; this command does not cancel the subscription.`,
		FlagSet:   fs,
		UsageFunc: shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			req := androidpublisher.CancelPlanTransitionRequest{
				ProductId: strings.TrimSpace(*productID),
				Etag:      strings.TrimSpace(*etag),
			}
			if strings.TrimSpace(*token) == "" {
				return fmt.Errorf("--token is required")
			}
			if req.ProductId == "" {
				return fmt.Errorf("--product-id is required")
			}
			service, pkg, err := v2TokenTarget(ctx, *packageName, *token)
			if err != nil {
				return err
			}
			ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
			defer cancel()

			if _, err := service.API.Purchases.Subscriptionsv2.Cancelplantransition(pkg, *token, &req).Context(ctx).Do(); err != nil {
				return shared.WrapGoogleAPIError("cancel plan transition", err)
			}
			result := map[string]any{"canceled": true, "token": *token, "productId": req.ProductId}
			return shared.PrintOutputContext(ctx, result, *outputFlag, *pretty)
		},
	}
}
