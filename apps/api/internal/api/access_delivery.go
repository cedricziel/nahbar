package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/accessdelivery"
	"matthias/api/internal/db"
)

type pendingLinkDelivery struct {
	userID, email, phone string
	link                 PasswordLink
}

type linkDelivery struct {
	Email string `json:"email"`
	SMS   string `json:"sms"`
}

func (d linkDelivery) needsFallback() bool {
	return d.Email != "sent" && d.SMS != "sent"
}

// Commit the links before handing them to providers. A rolled back import must
// never send invitations for logins that do not exist.
func (s *Server) commitBeforeDelivery(r *http.Request) error {
	ctx := r.Context()
	if buf := actionBufferFrom(ctx); buf != nil {
		for _, action := range buf.take() {
			action.write(ctx, s.q(r))
		}
		buf.flushedBeforeCommit = true
	}
	return ctx.Value(commitTenantKey).(func(context.Context) error)(ctx)
}

func (s *Server) deliverLinks(r *http.Request, pending []pendingLinkDelivery) []linkDelivery {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	results := make([]linkDelivery, len(pending))
	var sends sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i, item := range pending {
		link := strings.TrimRight(s.cfg.PublicBaseURL, "/") + "/passwort-festlegen?" +
			url.Values{"token": {item.link.Token}}.Encode()
		for _, target := range []struct {
			channel accessdelivery.Channel
			to      string
			result  *string
		}{
			{accessdelivery.Email, strings.TrimSpace(item.email), &results[i].Email},
			{accessdelivery.SMS, strings.TrimSpace(item.phone), &results[i].SMS},
		} {
			*target.result = "missing"
			if target.to == "" {
				continue
			}
			*target.result = "failed"
			select {
			case slots <- struct{}{}:
				sends.Go(func() {
					defer func() { <-slots }()
					if ctx.Err() == nil && s.delivery.Send(ctx, target.channel, accessdelivery.Message{To: target.to, Link: link}) == nil {
						*target.result = "sent"
					}
				})
			case <-ctx.Done():
			}
		}
	}
	sends.Wait()
	s.auditLinkDelivery(r, pending, results)
	return results
}

func (s *Server) auditLinkDelivery(r *http.Request, pending []pendingLinkDelivery, results []linkDelivery) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
	defer cancel()
	caller := claimsFrom(ctx)
	err := s.withTenantTx(ctx, db.Actor{
		TenantID: caller.TenantID, Channel: requestChannel(r, caller),
		UserID: caller.UserID, APIKeyID: caller.APIKeyID, RequestID: middleware.GetReqID(ctx),
	}, func(tx pgx.Tx) error {
		for i, item := range pending {
			entry := newBufferedAction(caller, "deliver_link", "user", item.userID, nil, results[i])
			if err := entry.insert(ctx, tx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		for _, result := range results {
			slog.Warn("could not write delivery audit", "email", result.Email, "sms", result.SMS)
		}
	}
}
