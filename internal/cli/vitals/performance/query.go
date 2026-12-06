package performance

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"google.golang.org/api/playdeveloperreporting/v1beta1"

	"github.com/tamtom/play-console-cli/internal/cli/shared"
	"github.com/tamtom/play-console-cli/internal/reportingclient"
	"github.com/tamtom/play-console-cli/internal/vitalswindow"
)

const defaultMetricQueryPageSize int64 = 1000

var newReportingService = reportingclient.NewService

var (
	startupMetrics = []string{
		"slowStartRate",
		"slowStartRate7dUserWeighted",
		"slowStartRate28dUserWeighted",
		"distinctUsers",
	}
	renderingMetrics = []string{
		"slowRenderingRate20Fps",
		"slowRenderingRate20Fps7dUserWeighted",
		"slowRenderingRate20Fps28dUserWeighted",
		"slowRenderingRate30Fps",
		"slowRenderingRate30Fps7dUserWeighted",
		"slowRenderingRate30Fps28dUserWeighted",
		"distinctUsers",
	}
	excessiveWakeupMetrics = []string{
		"excessiveWakeupRate",
		"excessiveWakeupRate7dUserWeighted",
		"excessiveWakeupRate28dUserWeighted",
		"distinctUsers",
	}
	stuckBackgroundWakelockMetrics = []string{
		"stuckBgWakelockRate",
		"stuckBgWakelockRate7dUserWeighted",
		"stuckBgWakelockRate28dUserWeighted",
		"distinctUsers",
	}
)

type queryOptions struct {
	from      string
	to        string
	dimension string
	paginate  bool
}

func executeStartupQuery(ctx context.Context, packageName string, opts queryOptions, outputFlag string, pretty bool) error {
	service, err := newReportingService(ctx)
	if err != nil {
		return err
	}
	pkg := shared.ResolvePackageName(packageName, service.Cfg)
	if strings.TrimSpace(pkg) == "" {
		return fmt.Errorf("--package is required")
	}

	ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
	defer cancel()

	result, err := querySlowStartRate(ctx, service, pkg, opts)
	if err != nil {
		return err
	}
	return shared.PrintOutputContext(ctx, result, outputFlag, pretty)
}

func executeRenderingQuery(ctx context.Context, packageName string, opts queryOptions, outputFlag string, pretty bool) error {
	service, err := newReportingService(ctx)
	if err != nil {
		return err
	}
	pkg := shared.ResolvePackageName(packageName, service.Cfg)
	if strings.TrimSpace(pkg) == "" {
		return fmt.Errorf("--package is required")
	}

	ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
	defer cancel()

	result, err := querySlowRenderingRate(ctx, service, pkg, opts)
	if err != nil {
		return err
	}
	return shared.PrintOutputContext(ctx, result, outputFlag, pretty)
}

func executeBatteryQuery(ctx context.Context, packageName, metricType string, opts queryOptions, outputFlag string, pretty bool) error {
	service, err := newReportingService(ctx)
	if err != nil {
		return err
	}
	pkg := shared.ResolvePackageName(packageName, service.Cfg)
	if strings.TrimSpace(pkg) == "" {
		return fmt.Errorf("--package is required")
	}

	ctx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
	defer cancel()

	normalizedType := strings.ToLower(strings.TrimSpace(metricType))
	var result interface{}
	switch normalizedType {
	case "":
		wakeup, err := queryExcessiveWakeupRate(ctx, service, pkg, opts)
		if err != nil {
			return err
		}
		wakelock, err := queryStuckBackgroundWakelockRate(ctx, service, pkg, opts)
		if err != nil {
			return err
		}
		result = map[string]interface{}{
			"wakeup":   wakeup,
			"wakelock": wakelock,
		}
	case "wakeup":
		result, err = queryExcessiveWakeupRate(ctx, service, pkg, opts)
	case "wakelock":
		result, err = queryStuckBackgroundWakelockRate(ctx, service, pkg, opts)
	}
	if err != nil {
		return err
	}
	return shared.PrintOutputContext(ctx, result, outputFlag, pretty)
}

func querySlowStartRate(ctx context.Context, service *reportingclient.Service, pkg string, opts queryOptions) (interface{}, error) {
	timelineSpec, err := dailyTimeline(ctx, service, pkg, "slowStartRateMetricSet", opts)
	if err != nil {
		return nil, err
	}

	name := metricSetName(pkg, "slowStartRateMetricSet")
	if !opts.paginate {
		resp, err := service.API.Vitals.Slowstartrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QuerySlowStartRateMetricSetRequest{
			Dimensions:   startupDimensions(opts.dimension),
			Metrics:      append([]string(nil), startupMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query slow start rate metrics", err)
		}
		return resp, nil
	}

	var rows []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow
	pageToken := ""
	guard := shared.NewPaginationGuard(0)
	for {
		resp, err := service.API.Vitals.Slowstartrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QuerySlowStartRateMetricSetRequest{
			Dimensions:   startupDimensions(opts.dimension),
			Metrics:      append([]string(nil), startupMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			PageToken:    pageToken,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query slow start rate metrics", err)
		}
		rows = append(rows, resp.Rows...)
		done, err := guard.Advance(resp.NextPageToken)
		if err != nil {
			return nil, err
		}
		if done {
			break
		}
		pageToken = resp.NextPageToken
	}
	return rows, nil
}

func querySlowRenderingRate(ctx context.Context, service *reportingclient.Service, pkg string, opts queryOptions) (interface{}, error) {
	timelineSpec, err := dailyTimeline(ctx, service, pkg, "slowRenderingRateMetricSet", opts)
	if err != nil {
		return nil, err
	}

	name := metricSetName(pkg, "slowRenderingRateMetricSet")
	if !opts.paginate {
		resp, err := service.API.Vitals.Slowrenderingrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QuerySlowRenderingRateMetricSetRequest{
			Dimensions:   buildDimensions(opts.dimension),
			Metrics:      append([]string(nil), renderingMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query slow rendering rate metrics", err)
		}
		return resp, nil
	}

	var rows []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow
	pageToken := ""
	guard := shared.NewPaginationGuard(0)
	for {
		resp, err := service.API.Vitals.Slowrenderingrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QuerySlowRenderingRateMetricSetRequest{
			Dimensions:   buildDimensions(opts.dimension),
			Metrics:      append([]string(nil), renderingMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			PageToken:    pageToken,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query slow rendering rate metrics", err)
		}
		rows = append(rows, resp.Rows...)
		done, err := guard.Advance(resp.NextPageToken)
		if err != nil {
			return nil, err
		}
		if done {
			break
		}
		pageToken = resp.NextPageToken
	}
	return rows, nil
}

func queryExcessiveWakeupRate(ctx context.Context, service *reportingclient.Service, pkg string, opts queryOptions) (interface{}, error) {
	timelineSpec, err := dailyTimeline(ctx, service, pkg, "excessiveWakeupRateMetricSet", opts)
	if err != nil {
		return nil, err
	}

	name := metricSetName(pkg, "excessiveWakeupRateMetricSet")
	if !opts.paginate {
		resp, err := service.API.Vitals.Excessivewakeuprate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QueryExcessiveWakeupRateMetricSetRequest{
			Dimensions:   buildDimensions(opts.dimension),
			Metrics:      append([]string(nil), excessiveWakeupMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query excessive wakeup rate metrics", err)
		}
		return resp, nil
	}

	var rows []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow
	pageToken := ""
	guard := shared.NewPaginationGuard(0)
	for {
		resp, err := service.API.Vitals.Excessivewakeuprate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QueryExcessiveWakeupRateMetricSetRequest{
			Dimensions:   buildDimensions(opts.dimension),
			Metrics:      append([]string(nil), excessiveWakeupMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			PageToken:    pageToken,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query excessive wakeup rate metrics", err)
		}
		rows = append(rows, resp.Rows...)
		done, err := guard.Advance(resp.NextPageToken)
		if err != nil {
			return nil, err
		}
		if done {
			break
		}
		pageToken = resp.NextPageToken
	}
	return rows, nil
}

func queryStuckBackgroundWakelockRate(ctx context.Context, service *reportingclient.Service, pkg string, opts queryOptions) (interface{}, error) {
	timelineSpec, err := dailyTimeline(ctx, service, pkg, "stuckBackgroundWakelockRateMetricSet", opts)
	if err != nil {
		return nil, err
	}

	name := metricSetName(pkg, "stuckBackgroundWakelockRateMetricSet")
	if !opts.paginate {
		resp, err := service.API.Vitals.Stuckbackgroundwakelockrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QueryStuckBackgroundWakelockRateMetricSetRequest{
			Dimensions:   buildDimensions(opts.dimension),
			Metrics:      append([]string(nil), stuckBackgroundWakelockMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query stuck background wakelock rate metrics", err)
		}
		return resp, nil
	}

	var rows []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1MetricsRow
	pageToken := ""
	guard := shared.NewPaginationGuard(0)
	for {
		resp, err := service.API.Vitals.Stuckbackgroundwakelockrate.Query(name, &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1QueryStuckBackgroundWakelockRateMetricSetRequest{
			Dimensions:   buildDimensions(opts.dimension),
			Metrics:      append([]string(nil), stuckBackgroundWakelockMetrics...),
			PageSize:     defaultMetricQueryPageSize,
			PageToken:    pageToken,
			TimelineSpec: timelineSpec,
		}).Context(ctx).Do()
		if err != nil {
			return nil, shared.WrapGoogleAPIError("query stuck background wakelock rate metrics", err)
		}
		rows = append(rows, resp.Rows...)
		done, err := guard.Advance(resp.NextPageToken)
		if err != nil {
			return nil, err
		}
		if done {
			break
		}
		pageToken = resp.NextPageToken
	}
	return rows, nil
}

// dailyTimeline builds the DAILY timeline from the freshness of the metric
// set. Play requires a timelineSpec and rejects an end after the freshness.
func dailyTimeline(ctx context.Context, service *reportingclient.Service, pkg, set string, opts queryOptions) (*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1TimelineSpec, error) {
	spec, warnings, err := vitalswindow.ForMetricSet(ctx, service.API.Vitals, pkg, set, opts.from, opts.to)
	if err != nil {
		return nil, err
	}
	for _, warning := range warnings {
		fmt.Fprintf(shared.Stderr(ctx), "Warning: %s\n", warning)
	}
	return spec, nil
}

func buildDimensions(dimension string) []string {
	trimmed := strings.TrimSpace(dimension)
	if trimmed == "" {
		return nil
	}
	return []string{trimmed}
}

// startupDimensions adds startType, which the slow start metric set requires.
func startupDimensions(dimension string) []string {
	dimensions := buildDimensions(dimension)
	if slices.Contains(dimensions, "startType") {
		return dimensions
	}
	return append([]string{"startType"}, dimensions...)
}

func metricSetName(pkg, metricSet string) string {
	return fmt.Sprintf("apps/%s/%s", pkg, metricSet)
}
