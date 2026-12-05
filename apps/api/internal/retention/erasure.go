package retention

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/erasure"
)

// ErasureResult counts the steps one run took.
type ErasureResult struct {
	Tenants     int
	CareRecords int
	Anonymized  int
}

// Erase finishes the erasure of archived clients and employees whose
// retention periods are over at now: care records first, the identity once
// every period is over. Each tenant runs in its own transaction with its
// own periods. It is idempotent.
func Erase(ctx context.Context, pool *pgxpool.Pool, now time.Time) (ErasureResult, error) {
	var res ErasureResult
	ids, err := tenantIDs(ctx, pool)
	if err != nil {
		return res, err
	}
	for _, id := range ids {
		if err := eraseTenant(ctx, pool, id, now, &res); err != nil {
			return res, fmt.Errorf("tenant %s: %w", id, err)
		}
		res.Tenants++
	}
	return res, nil
}

func eraseTenant(ctx context.Context, pool *pgxpool.Pool, tenantID string, now time.Time, res *ErasureResult) error {
	return inTenant(ctx, pool, tenantID, jobErasure, func(tx pgx.Tx) error {
		clients, employees, err := erasure.Due(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		process := func(kind erasure.Kind, ids []string) error {
			for _, id := range ids {
				plan, err := erasure.Preview(ctx, tx, tenantID, kind, id, now)
				if err != nil {
					return err
				}
				steps, err := erasure.ProcessDue(ctx, tx, tenantID, plan, erasure.Actor{}, now)
				if err != nil {
					return err
				}
				if slices.Contains(steps, erasure.ActionCareRecords) {
					res.CareRecords++
				}
				if slices.Contains(steps, erasure.ActionAnonymize) {
					res.Anonymized++
				}
			}
			return nil
		}
		if err := process(erasure.Client, clients); err != nil {
			return err
		}
		return process(erasure.Employee, employees)
	})
}
