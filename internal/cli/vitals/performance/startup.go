package performance

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/peterbourgon/ff/v3/ffcli"

	"github.com/tamtom/play-console-cli/internal/cli/shared"
)

// StartupCommand returns the startup performance metrics subcommand.
func StartupCommand() *ffcli.Command {
	fs := flag.NewFlagSet("performance startup", flag.ExitOnError)
	packageName := fs.String("package", "", "Package name (applicationId)")
	from := fs.String("from", "", "Start date (YYYY-MM-DD, inclusive; default: 30 days before the end)")
	to := fs.String("to", "", "End date (YYYY-MM-DD, inclusive; default: the latest day with data)")
	dimension := fs.String("dimension", "", "Breakdown dimension (e.g. apiLevel, deviceModel, country)")
	outputFlag := fs.String("output", "json", "Output format: json (default), table, markdown")
	pretty := fs.Bool("pretty", false, "Pretty-print JSON output")
	paginate := fs.Bool("paginate", false, "Fetch all pages")

	return &ffcli.Command{
		Name:       "startup",
		ShortUsage: "gplay vitals performance startup --package <name> [flags]",
		ShortHelp:  "Get app startup time metrics.",
		LongHelp: `Get app startup time metrics.

Returns slow start rates for the specified package and date range, broken
down by start type (cold, warm, hot), which Play requires. Use --dimension to
add a breakdown by API level, device model, or country.`,
		FlagSet:   fs,
		UsageFunc: shared.DefaultUsageFunc,
		Exec: func(ctx context.Context, args []string) error {
			if err := shared.ValidateOutputFlags(*outputFlag, *pretty); err != nil {
				return err
			}
			if strings.TrimSpace(*packageName) == "" {
				return fmt.Errorf("--package is required")
			}
			return executeStartupQuery(ctx, *packageName, queryOptions{
				from:      *from,
				to:        *to,
				dimension: *dimension,
				paginate:  *paginate,
			}, *outputFlag, *pretty)
		},
	}
}
