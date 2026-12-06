package tracks

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/peterbourgon/ff/v3/ffcli"
	"google.golang.org/api/androidpublisher/v3"

	"github.com/tamtom/play-console-cli/internal/cli/shared"
	"github.com/tamtom/play-console-cli/internal/playclient"
)

var newPlayService = playclient.NewService

func TracksCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks", flag.ExitOnError)
	return &ffcli.Command{
		Name:       "tracks",
		ShortUsage: "gplay tracks <subcommand> [flags]",
		ShortHelp:  "Manage release tracks in an edit.",
		FlagSet:    fs,
		UsageFunc:  shared.DefaultUsageFunc,
		Subcommands: []*ffcli.Command{
			ListCommand(),
			GetCommand(),
			CreateCommand(),
			UpdateCommand(),
			PatchCommand(),
			ReleasesCommand(),
		},
		Exec: func(ctx context.Context, args []string) error {
			if len(args) == 0 {
				return flag.ErrHelp
			}
			return flag.ErrHelp
		},
	}
}

func ReleasesCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks releases", flag.ExitOnError)
	return &ffcli.Command{
		Name:       "releases",
		ShortUsage: "gplay tracks releases <subcommand> [flags]",
		ShortHelp:  "List published releases for a track.",
		FlagSet:    fs,
		UsageFunc:  shared.DefaultUsageFunc,
		Subcommands: []*ffcli.Command{
			ReleasesListCommand(),
		},
		Exec: func(ctx context.Context, args []string) error {
			if len(args) == 0 {
				return flag.ErrHelp
			}
			return flag.ErrHelp
		},
	}
}

func ReleasesListCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks releases list", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	track := fs.String("track", "", "Track name (production, beta, alpha, internal, or custom track)")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "list",
		ShortUsage: "gplay tracks releases list --package <name> --track <name>",
		ShortHelp:  "List non-obsolete published releases for a track.",
		LongHelp: `List non-obsolete releases for a track using the
applications.tracks.releases.list API. This does not require an edit ID.`,
		FlagSet:   fs,
		UsageFunc: shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			if strings.TrimSpace(*track) == "" {
				return fmt.Errorf("--track is required")
			}
			service, err := newPlayService(ctx)
			if err != nil {
				return err
			}
			pkg := shared.ResolvePackageName(*packageName, service.Cfg)
			if strings.TrimSpace(pkg) == "" {
				return fmt.Errorf("--package is required")
			}

			ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
			defer cancel()

			parent := fmt.Sprintf("applications/%s/tracks/%s", pkg, *track)
			resp, err := service.API.Applications.Tracks.Releases.List(parent).Context(ctx).Do()
			if err != nil {
				return shared.WrapGoogleAPIError("list track releases", err)
			}
			return shared.PrintOutputContext(ctx, resp, *outputFlag, *pretty)
		},
	}
}

func ListCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks list", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	editID := fs.String("edit", "", "Edit ID (optional: without it, a temporary edit is opened, read, and deleted)")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "list",
		ShortUsage: "gplay tracks list --package <name> [--edit <id>]",
		ShortHelp:  "List tracks in an edit.",
		FlagSet:    fs,
		UsageFunc:  shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			service, err := playclient.NewService(ctx)
			if err != nil {
				return err
			}
			pkg := shared.ResolvePackageName(*packageName, service.Cfg)
			if strings.TrimSpace(pkg) == "" {
				return fmt.Errorf("--package is required")
			}
			ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
			defer cancel()
			edit, closeEdit, err := playclient.ReadOnlyEdit(ctx, service, pkg, *editID)
			if err != nil {
				return err
			}
			defer closeEdit()

			call := service.API.Edits.Tracks.List(pkg, edit).Context(ctx)
			resp, err := call.Do()
			if err != nil {
				return err
			}

			return shared.PrintOutputContext(ctx, resp, *outputFlag, *pretty)
		},
	}
}

func GetCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks get", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	editID := fs.String("edit", "", "Edit ID (optional: without it, a temporary edit is opened, read, and deleted)")
	track := fs.String("track", "", "Track name (production, beta, alpha, internal)")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "get",
		ShortUsage: "gplay tracks get --package <name> [--edit <id>] --track <name>",
		ShortHelp:  "Get a track in an edit.",
		FlagSet:    fs,
		UsageFunc:  shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			if strings.TrimSpace(*track) == "" {
				return fmt.Errorf("--track is required")
			}
			service, err := playclient.NewService(ctx)
			if err != nil {
				return err
			}
			pkg := shared.ResolvePackageName(*packageName, service.Cfg)
			if strings.TrimSpace(pkg) == "" {
				return fmt.Errorf("--package is required")
			}
			ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
			defer cancel()
			edit, closeEdit, err := playclient.ReadOnlyEdit(ctx, service, pkg, *editID)
			if err != nil {
				return err
			}
			defer closeEdit()
			resp, err := service.API.Edits.Tracks.Get(pkg, edit, *track).Context(ctx).Do()
			if err != nil {
				return err
			}
			return shared.PrintOutputContext(ctx, resp, *outputFlag, *pretty)
		},
	}
}

func CreateCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks create", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	editID := fs.String("edit", "", "Edit ID")
	track := fs.String("track", "", "Track name to create")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "create",
		ShortUsage: "gplay tracks create --package <name> --edit <id> --track <name>",
		ShortHelp:  "Create a new custom track.",
		LongHelp: `Create a new custom track.

Use this to create custom testing tracks beyond the standard
production, beta, alpha, and internal tracks.`,
		FlagSet:   fs,
		UsageFunc: shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			if strings.TrimSpace(*track) == "" {
				return fmt.Errorf("--track is required")
			}
			service, err := playclient.NewService(ctx)
			if err != nil {
				return err
			}
			pkg := shared.ResolvePackageName(*packageName, service.Cfg)
			if strings.TrimSpace(pkg) == "" {
				return fmt.Errorf("--package is required")
			}
			if strings.TrimSpace(*editID) == "" {
				return fmt.Errorf("--edit is required")
			}

			trackObj := &androidpublisher.TrackConfig{
				Track: *track,
			}

			ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
			defer cancel()

			resp, err := service.API.Edits.Tracks.Create(pkg, *editID, trackObj).Context(ctx).Do()
			if err != nil {
				return err
			}
			return shared.PrintOutputContext(ctx, resp, *outputFlag, *pretty)
		},
	}
}

func UpdateCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks update", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	editID := fs.String("edit", "", "Edit ID")
	track := fs.String("track", "", "Track name")
	releasesJSON := fs.String("releases", "", "JSON array of track releases (or @file)")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "update",
		ShortUsage: "gplay tracks update --package <name> --edit <id> --track <name> --releases <json>",
		ShortHelp:  "Update a track.",
		FlagSet:    fs,
		UsageFunc:  shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			return updateTrack(ctx, *packageName, *editID, *track, *releasesJSON, *outputFlag, *pretty, false)
		},
	}
}

func PatchCommand() *ffcli.Command {
	fs := flag.NewFlagSet("tracks patch", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	editID := fs.String("edit", "", "Edit ID")
	track := fs.String("track", "", "Track name")
	releasesJSON := fs.String("releases", "", "JSON array of track releases (or @file)")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")

	return &ffcli.Command{
		Name:       "patch",
		ShortUsage: "gplay tracks patch --package <name> --edit <id> --track <name> --releases <json>",
		ShortHelp:  "Patch a track.",
		FlagSet:    fs,
		UsageFunc:  shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			return updateTrack(ctx, *packageName, *editID, *track, *releasesJSON, *outputFlag, *pretty, true)
		},
	}
}

func updateTrack(ctx context.Context, packageName, editID, track, releasesJSON, outputFlag string, pretty, patch bool) error {
	if err := shared.ValidateOutputFlags(outputFlag, pretty); err != nil {
		return err
	}
	if strings.TrimSpace(track) == "" {
		return fmt.Errorf("--track is required")
	}
	if strings.TrimSpace(releasesJSON) == "" {
		return fmt.Errorf("--releases is required")
	}

	service, err := playclient.NewService(ctx)
	if err != nil {
		return err
	}
	pkg := shared.ResolvePackageName(packageName, service.Cfg)
	if strings.TrimSpace(pkg) == "" {
		return fmt.Errorf("--package is required")
	}
	if strings.TrimSpace(editID) == "" {
		return fmt.Errorf("--edit is required")
	}

	var releases []*androidpublisher.TrackRelease
	if err := shared.LoadJSONArg(releasesJSON, &releases); err != nil {
		return fmt.Errorf("invalid releases JSON: %w", err)
	}

	trackObj := &androidpublisher.Track{Track: track, Releases: releases}

	ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
	defer cancel()

	if patch {
		resp, err := service.API.Edits.Tracks.Patch(pkg, editID, track, trackObj).Context(ctx).Do()
		if err != nil {
			return err
		}
		return shared.PrintOutputContext(ctx, resp, outputFlag, pretty)
	}

	resp, err := service.API.Edits.Tracks.Update(pkg, editID, track, trackObj).Context(ctx).Do()
	if err != nil {
		return err
	}
	return shared.PrintOutputContext(ctx, resp, outputFlag, pretty)
}
