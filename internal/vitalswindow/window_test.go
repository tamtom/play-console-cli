package vitalswindow

import (
	"strings"
	"testing"
	"time"

	"google.golang.org/api/playdeveloperreporting/v1beta1"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func specDates(spec *playdeveloperreporting.GooglePlayDeveloperReportingV1beta1TimelineSpec) (string, string) {
	f := func(d *playdeveloperreporting.GoogleTypeDateTime) string {
		return time.Date(int(d.Year), time.Month(d.Month), int(d.Day), 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	}
	return f(spec.StartTime), f(spec.EndTime)
}

// Play reports the freshness as an exclusive end: "2026-10-17 00:00" means
// that 2026-10-16 is the last day with data.
var fresh = day("2026-10-17")

func TestDailyDefaultsToAWindowThatEndsAtTheFreshness(t *testing.T) {
	spec, warnings, err := Daily("", "", fresh, true)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if spec.AggregationPeriod != "DAILY" {
		t.Fatalf("aggregation = %s", spec.AggregationPeriod)
	}
	start, end := specDates(spec)
	if start != "2026-09-17" || end != "2026-10-17" {
		t.Fatalf("window = %s..%s", start, end)
	}
}

func TestDailyFromOnlyEndsAtTheFreshness(t *testing.T) {
	spec, _, err := Daily("2026-10-10", "", fresh, true)
	if err != nil {
		t.Fatal(err)
	}
	if start, end := specDates(spec); start != "2026-10-10" || end != "2026-10-17" {
		t.Fatalf("window = %s..%s", start, end)
	}
}

func TestDailyToIsInclusive(t *testing.T) {
	spec, warnings, err := Daily("2026-10-10", "2026-10-15", fresh, true)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if start, end := specDates(spec); start != "2026-10-10" || end != "2026-10-16" {
		t.Fatalf("window = %s..%s", start, end)
	}
}

func TestDailyClampsAToAfterTheLatestData(t *testing.T) {
	spec, warnings, err := Daily("2026-10-10", "2026-10-17", fresh, true)
	if err != nil {
		t.Fatal(err)
	}
	if start, end := specDates(spec); start != "2026-10-10" || end != "2026-10-17" {
		t.Fatalf("window = %s..%s", start, end)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "2026-10-16") {
		t.Fatalf("warnings = %v", warnings)
	}
}

func TestDailyRejectsAFromAfterTheLatestData(t *testing.T) {
	_, _, err := Daily("2026-10-17", "", fresh, true)
	if err == nil || !strings.Contains(err.Error(), "2026-10-16") {
		t.Fatalf("err = %v", err)
	}
}

func TestDailyRejectsFromAfterTo(t *testing.T) {
	if _, _, err := Daily("2026-10-12", "2026-10-10", fresh, true); err == nil {
		t.Fatal("want error")
	}
}

func TestDailyRejectsBadDates(t *testing.T) {
	if _, _, err := Daily("2026/10/12", "", fresh, true); err == nil || !strings.Contains(err.Error(), "--from") {
		t.Fatalf("err = %v", err)
	}
}

func TestDailyWithoutFreshnessKeepsTheGivenDates(t *testing.T) {
	spec, _, err := Daily("2026-10-10", "2026-10-20", time.Time{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if start, end := specDates(spec); start != "2026-10-10" || end != "2026-10-21" {
		t.Fatalf("window = %s..%s", start, end)
	}
}

func TestLatestDailyEndReadsTheDailyFreshness(t *testing.T) {
	info := &playdeveloperreporting.GooglePlayDeveloperReportingV1beta1FreshnessInfo{
		Freshnesses: []*playdeveloperreporting.GooglePlayDeveloperReportingV1beta1FreshnessInfoFreshness{
			{AggregationPeriod: "HOURLY", LatestEndTime: &playdeveloperreporting.GoogleTypeDateTime{Year: 2026, Month: 10, Day: 18, Hours: 5}},
			{AggregationPeriod: "DAILY", LatestEndTime: &playdeveloperreporting.GoogleTypeDateTime{Year: 2026, Month: 10, Day: 17}},
		},
	}
	got, ok := LatestDailyEnd(info)
	if !ok || !got.Equal(fresh) {
		t.Fatalf("got %v %v", got, ok)
	}
}
