package retention

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AccessLogResult counts the monthly partitions of the access log the run
// created and dropped.
type AccessLogResult struct{ Created, Dropped int }

// MaintainAccessLog creates the partitions of the current and the next month
// and drops those that ended more than HistoryYears ago, whole, so no row is
// deleted one by one. The partitions belong to no tenant, so the run has no
// tenant context.
func MaintainAccessLog(ctx context.Context, pool *pgxpool.Pool) (AccessLogResult, error) {
	var res AccessLogResult
	err := pool.QueryRow(ctx, `SELECT ensure_access_log_partitions(), drop_expired_access_log()`).Scan(&res.Created, &res.Dropped)
	return res, err
}

// MaintainAccessLogAndLog runs one maintenance of the access log.
func MaintainAccessLogAndLog(ctx context.Context, pool *pgxpool.Pool) error {
	res, err := MaintainAccessLog(ctx, pool)
	if err != nil {
		slog.Error("access log retention failed", "error", err)
		return err
	}
	slog.Info("access log retention finished", "partitionsCreated", res.Created, "partitionsDropped", res.Dropped)
	return nil
}
