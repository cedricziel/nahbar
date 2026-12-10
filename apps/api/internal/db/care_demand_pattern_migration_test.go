package db

import (
	"context"
	"testing"
)

// Story: betreuungsbedarf: Bedarf nach dem Einspielen
func TestCareDemandPatternMigrationKeepsExistingDemandWeekly(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "067"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	insert := func(first, last string, visits, weeks, minutes any) string {
		return p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_visits, care_interval_weeks, care_minutes)
			VALUES ($1, $2, $3, '1950-01-01', $4, $5, $6) RETURNING id::text`, tenant, first, last, visits, weeks, minutes)
	}
	weekly := insert("Renate", "Lange", 2, 1, 90)
	fortnightly := insert("Werner", "Müller", 1, 2, 180)
	none := insert("Hans", "Becker", nil, nil, 60)
	history := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity_id=$1`, weekly)

	if err := migrateBefore(ctx, pool, "083"); err != nil {
		t.Fatal(err)
	}
	read := func(id string) string {
		return p.scalar(`SELECT COALESCE(care_pattern, '-') || '/' || COALESCE(care_visits::text, '-') || '/' ||
			COALESCE(care_interval_weeks::text, '-') || '/' || COALESCE(care_weekdays::text, '-') || '/' || care_skip_holidays::text
			FROM clients WHERE id=$1`, id)
	}
	for name, want := range map[string]struct{ id, state string }{
		"2 visits every week":    {weekly, "weekly/2/1/-/false"},
		"1 visit every 2nd week": {fortnightly, "weekly/1/2/-/false"},
		"minutes without rhythm": {none, "-/-/-/-/false"},
	} {
		if got := read(want.id); got != want.state {
			t.Errorf("%s: pattern/visits/weeks/weekdays/skip = %s, want %s", name, got, want.state)
		}
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity_id=$1`, weekly); got != history {
		t.Errorf("history rows of the migrated client: %s, want %s (the backfill is nobody's change)", got, history)
	}

	update := func(set string, args ...any) error {
		_, err := pool.Exec(ctx, `UPDATE clients SET `+set+` WHERE id=$1`, append([]any{none}, args...)...)
		return err
	}
	for name, c := range map[string]struct {
		set string
		ok  bool
	}{
		"every third week with 2 visits":                        {`care_pattern='weekly', care_visits=2, care_interval_weeks=3`, true},
		"every 12th week":                                       {`care_pattern='weekly', care_visits=1, care_interval_weeks=12`, true},
		"every 13th week":                                       {`care_pattern='weekly', care_visits=1, care_interval_weeks=13`, false},
		"wish days matching the visits":                         {`care_pattern='weekly', care_visits=2, care_interval_weeks=1, care_weekdays='{1,4}'`, true},
		"wish days not matching":                                {`care_pattern='weekly', care_visits=2, care_interval_weeks=1, care_weekdays='{1,3,4}'`, false},
		"only visits and weeks, as the previous release writes": {`care_visits=2, care_interval_weeks=1`, true},
		"weekly without visits":                                 {`care_pattern='weekly', care_visits=NULL, care_interval_weeks=NULL`, false},
		"workdays":                                              {`care_pattern='daily', care_visits=NULL, care_interval_weeks=NULL, care_daily_kind='workdays'`, true},
		"every 3rd day":                                         {`care_pattern='daily', care_visits=NULL, care_interval_weeks=NULL, care_daily_kind='every_n', care_interval_days=3`, true},
		"every Nth day without N":                               {`care_pattern='daily', care_visits=NULL, care_interval_weeks=NULL, care_daily_kind='every_n'`, false},
		"daily without kind":                                    {`care_pattern='daily', care_visits=NULL, care_interval_weeks=NULL`, false},
		"sundays and holidays, skip":                            {`care_pattern='daily', care_visits=NULL, care_interval_weeks=NULL, care_daily_kind='sundays_holidays', care_skip_holidays=true`, false},
		"first Monday of the month":                             {`care_pattern='monthly', care_visits=NULL, care_interval_weeks=NULL, care_month_ordinal=1, care_weekday=1`, true},
		"last Friday of the month":                              {`care_pattern='monthly', care_visits=NULL, care_interval_weeks=NULL, care_month_ordinal=-1, care_weekday=5`, true},
		"monthly without weekday":                               {`care_pattern='monthly', care_visits=NULL, care_interval_weeks=NULL, care_month_ordinal=1`, false},
		"on demand":                                             {`care_pattern='on_demand', care_visits=NULL, care_interval_weeks=NULL`, true},
		"on demand with visits":                                 {`care_pattern='on_demand', care_visits=1, care_interval_weeks=1`, false},
		"unknown pattern":                                       {`care_pattern='yearly', care_visits=NULL, care_interval_weeks=NULL`, false},
		"rhythm fields without a pattern":                       {`care_pattern=NULL, care_visits=NULL, care_interval_weeks=NULL, care_daily_kind='workdays'`, false},
	} {
		// every case starts from the plain demand of the migrated client
		if _, err := pool.Exec(ctx, `UPDATE clients SET care_pattern=NULL, care_visits=NULL, care_interval_weeks=NULL, care_weekdays=NULL,
			care_daily_kind=NULL, care_interval_days=NULL, care_month_ordinal=NULL, care_weekday=NULL, care_skip_holidays=false WHERE id=$1`, none); err != nil {
			t.Fatal(err)
		}
		if err := update(c.set); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want accepted = %v", name, err, c.ok)
		}
	}
}
