package api

// replanHoliday is visits.replan_reason of a series visit on a holiday the
// series skips. A visit with a reason is unplanned: not binding until the
// office resolves it, so published plans, the field app, hours, utilization,
// forecast and billing leave it out (see boundVisitSQL).
const replanHoliday = "holiday"

// boundVisitSQL holds for the visits of alias v the plan stands behind.
const boundVisitSQL = `v.replan_reason IS NULL`
