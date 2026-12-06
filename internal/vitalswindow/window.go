// Package vitalswindow builds the DAILY timeline for Play Developer
// Reporting metric set queries. Play requires a timelineSpec, and it rejects
// an end date after the freshness of the metric set.
package vitalswindow

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/api/playdeveloperreporting/v1beta1"
)

// DefaultDays is the length of the window when --from is not set.
const DefaultDays = 30

const dateLayout = "2006-01-02"

// Daily returns a DAILY timelineSpec for the --from and --to flags. Both
// flags are inclusive dates. latestEnd is the exclusive end of the latest
// daily data (the freshness that Play reports); known is false when the
// freshness is not available.
//
//   - No --to: the window ends at latestEnd.
//   - No --from: the window starts DefaultDays before the end.
//   - A --to after the latest data is clamped, with a warning.
func Daily(from, to string, latestEnd time.Time, known bool) (*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1TimelineSpec, []string, error) {
	start, err := parseDate("--from", from)
	if err != nil {
		return nil, nil, err
	}
	last, err := parseDate("--to", to)
	if err != nil {
		return nil, nil, err
	}
	if !start.IsZero() && !last.IsZero() && start.After(last) {
		return nil, nil, fmt.Errorf("--from must be on or before --to")
	}

	var warnings []string
	var end time.Time // exclusive
	switch {
	case !last.IsZero():
		end = last.AddDate(0, 0, 1)
		if known && end.After(latestEnd) {
			warnings = append(warnings, fmt.Sprintf("--to %s is after the latest data (%s); using --to %s",
				last.Format(dateLayout), lastDay(latestEnd), lastDay(latestEnd)))
			end = latestEnd
		}
	case known:
		end = latestEnd
	default:
		now := time.Now().UTC()
		end = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}

	if start.IsZero() {
		start = end.AddDate(0, 0, -DefaultDays)
	}
	if !start.Before(end) {
		return nil, nil, fmt.Errorf("--from %s is after the latest data (%s); use --from %s or earlier",
			start.Format(dateLayout), lastDay(end), lastDay(end))
	}

	return &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1TimelineSpec{
		AggregationPeriod: "DAILY",
		StartTime:         googleDate(start),
		EndTime:           googleDate(end),
	}, warnings, nil
}

// LatestDailyEnd returns the exclusive end date of the available daily data.
func LatestDailyEnd(info *playdeveloperreporting.GooglePlayDeveloperReportingV1beta1FreshnessInfo) (time.Time, bool) {
	if info == nil {
		return time.Time{}, false
	}
	for _, freshness := range info.Freshnesses {
		if freshness == nil || freshness.AggregationPeriod != "DAILY" || freshness.LatestEndTime == nil {
			continue
		}
		end := freshness.LatestEndTime
		return time.Date(int(end.Year), time.Month(end.Month), int(end.Day), 0, 0, 0, 0, time.UTC), true
	}
	return time.Time{}, false
}

// Freshness reads the freshness of a metric set, for example
// "crashRateMetricSet".
func Freshness(ctx context.Context, vitals *playdeveloperreporting.VitalsService, pkg, set string) (*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1FreshnessInfo, error) {
	name := fmt.Sprintf("apps/%s/%s", pkg, set)
	switch set {
	case "crashRateMetricSet":
		resp, err := vitals.Crashrate.Get(name).Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		return resp.FreshnessInfo, nil
	case "anrRateMetricSet":
		resp, err := vitals.Anrrate.Get(name).Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		return resp.FreshnessInfo, nil
	case "slowStartRateMetricSet":
		resp, err := vitals.Slowstartrate.Get(name).Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		return resp.FreshnessInfo, nil
	case "slowRenderingRateMetricSet":
		resp, err := vitals.Slowrenderingrate.Get(name).Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		return resp.FreshnessInfo, nil
	case "excessiveWakeupRateMetricSet":
		resp, err := vitals.Excessivewakeuprate.Get(name).Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		return resp.FreshnessInfo, nil
	case "stuckBackgroundWakelockRateMetricSet":
		resp, err := vitals.Stuckbackgroundwakelockrate.Get(name).Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		return resp.FreshnessInfo, nil
	default:
		return nil, fmt.Errorf("unsupported metric set %s", name)
	}
}

// ForMetricSet reads the freshness of the metric set and returns the
// timeline for the flags.
func ForMetricSet(ctx context.Context, vitals *playdeveloperreporting.VitalsService, pkg, set, from, to string) (*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1TimelineSpec, []string, error) {
	// Check the flags before the API call.
	if _, _, err := Daily(from, to, time.Time{}, false); err != nil {
		return nil, nil, err
	}
	info, err := Freshness(ctx, vitals, pkg, set)
	if err != nil {
		return nil, nil, fmt.Errorf("read the freshness of %s: %w", set, err)
	}
	latest, known := LatestDailyEnd(info)
	return Daily(from, to, latest, known)
}

func parseDate(flagName, value string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(dateLayout, trimmed)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid %s date %q: expected YYYY-MM-DD", flagName, value)
	}
	return parsed, nil
}

func lastDay(exclusiveEnd time.Time) string {
	return exclusiveEnd.AddDate(0, 0, -1).Format(dateLayout)
}

func googleDate(t time.Time) *playdeveloperreporting.GoogleTypeDateTime {
	return &playdeveloperreporting.GoogleTypeDateTime{
		Year:  int64(t.Year()),
		Month: int64(t.Month()),
		Day:   int64(t.Day()),
	}
}
