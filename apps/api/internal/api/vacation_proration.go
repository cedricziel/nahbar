package api

import (
	"math"
	"time"
)

// proratedVacation is the share of the annual vacation an employee is entitled
// to in year when they enter or leave during it. Each full month of employment
// gives a twelfth: an entry on the 1st counts that month, any other entry
// starts counting with the next; an exit on the last day of a month counts
// that month, any other exit ends with the month before. The same rule
// applies to statutory and contractual vacation. Following § 5 BUrlG a
// fraction of at least half a day is rounded up to a whole day; a smaller one
// stays, to two places. start and exit are calendar dates (the time of day
// is ignored).
func proratedVacation(annual float64, year int, start time.Time, exit *time.Time) float64 {
	first, last := 1, 12
	if start.Year() > year {
		return 0
	}
	if start.Year() == year {
		first = int(start.Month())
		if start.Day() > 1 {
			first++
		}
	}
	if exit != nil {
		if exit.Year() < year {
			return 0
		}
		if exit.Year() == year {
			last = int(exit.Month())
			if exit.AddDate(0, 0, 1).Day() != 1 {
				last--
			}
		}
	}
	months := min(last-first+1, 12)
	if months <= 0 {
		return 0
	}
	if months == 12 {
		return annual
	}
	share := annual * float64(months) / 12
	if share-math.Floor(share) >= 0.5-1e-9 {
		return math.Ceil(share)
	}
	return round2(share)
}
