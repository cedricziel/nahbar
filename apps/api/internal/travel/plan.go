package travel

import "context"

type Place struct {
	Label string
	Point
}

// Stop is one visit of the day in check-in order. In and Out are the geotags
// recorded at check-in and check-out; Out is unset until the visit is done.
type Stop struct {
	VisitID   string
	ClientID  string
	Label     string
	In, Out   Point
	Completed bool
}

type LegKind string

const (
	// LegTo arrives at VisitID from home/office or the previous visit.
	LegTo LegKind = "to"
	// LegReturn leaves VisitID for home or office.
	LegReturn LegKind = "return"
)

type Leg struct {
	Kind               LegKind
	VisitID            string
	FromLabel, ToLabel string
	From, To           Point
	Distance           Distance
	Complete           bool
}

// PlanDay derives the trip chain of one employee and day: the first leg starts
// at home or office, whichever is closer to the first client; legs between
// consecutive visits of different clients follow; once the last visit is
// completed the return leg ends at home or office, whichever is closer.
func PlanDay(ctx context.Context, calc Calculator, home, office Place, stops []Stop) []Leg {
	if len(stops) == 0 {
		return nil
	}
	legs := make([]Leg, 0, len(stops)+1)

	first := stops[0]
	base, dist, ok := nearest(ctx, calc, home, office, first.In)
	legs = append(legs, Leg{
		Kind: LegTo, VisitID: first.VisitID,
		FromLabel: base.Label, ToLabel: first.Label,
		From: base.Point, To: first.In, Distance: dist, Complete: ok,
	})

	for i := 1; i < len(stops); i++ {
		prev, cur := stops[i-1], stops[i]
		if prev.ClientID == cur.ClientID {
			continue
		}
		dist, ok := calc.Distance(ctx, prev.Out, cur.In)
		legs = append(legs, Leg{
			Kind: LegTo, VisitID: cur.VisitID,
			FromLabel: prev.Label, ToLabel: cur.Label,
			From: prev.Out, To: cur.In, Distance: dist, Complete: ok,
		})
	}

	if last := stops[len(stops)-1]; last.Completed {
		base, dist, ok := nearest(ctx, calc, home, office, last.Out)
		legs = append(legs, Leg{
			Kind: LegReturn, VisitID: last.VisitID,
			FromLabel: last.Label, ToLabel: base.Label,
			From: last.Out, To: base.Point, Distance: dist, Complete: ok,
		})
	}
	return legs
}

// nearest picks home or office, whichever is closer to target; on a tie home
// wins. The closer one is only known when both positions are: with one missing
// the known distance may be the longer one, so ok is false.
func nearest(ctx context.Context, calc Calculator, home, office Place, target Point) (Place, Distance, bool) {
	if !home.Valid() || !office.Valid() || !target.Valid() {
		return Place{Label: home.Label}, Distance{}, false
	}
	homeDist, _ := calc.Distance(ctx, home.Point, target)
	officeDist, _ := calc.Distance(ctx, office.Point, target)
	if officeDist.Km < homeDist.Km {
		return office, officeDist, true
	}
	return home, homeDist, true
}
