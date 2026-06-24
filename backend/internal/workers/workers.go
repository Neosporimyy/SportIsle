package workers

import (
	"SGRS/internal/repository"
	"SGRS/pkg/logger"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/ringsaturn/tzf"
)

type Workers struct {
	db     *sql.DB
	repos  *repository.Repositories
	finder tzf.F
}

func NewWorkers(db *sql.DB, repos *repository.Repositories, finder tzf.F) *Workers {
	return &Workers{db: db, repos: repos, finder: finder}
}

func (w *Workers) Run(ctx context.Context) {
	go w.runHalfHour(ctx)
	go w.runDaily(ctx)
}

func (w *Workers) runHalfHour(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("hourly worker stopped")
			return
		case <-ticker.C:
			w.updatePastSlots(ctx)
			w.completeBookings(ctx)
		}
	}
}

func (w *Workers) runDaily(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("daily worker stopped")
			return
		case <-ticker.C:
			w.deleteOldSlots(ctx)
			w.generateSlots(ctx)
			w.checkMissedVisits(ctx)
			w.checkCancellation(ctx)
		}
	}
}

func (w *Workers) updatePastSlots(ctx context.Context) {
	_, err := w.db.ExecContext(ctx, `
        UPDATE time_slots SET status = 'past'
        WHERE status = 'available' AND start_time < NOW()`)
	if err != nil {
		logger.Errorf("failed to update past slots: %v", err)
	}
}

func (w *Workers) completeBookings(ctx context.Context) {
	_, err := w.db.ExecContext(ctx, `
        UPDATE bookings SET status = 'completed', updated_at = NOW()
        WHERE status = 'confirmed' AND end_time < NOW()`)
	if err != nil {
		logger.Errorf("failed to complete past bookings: %v", err)
	}
}

func (w *Workers) deleteOldSlots(ctx context.Context) {
	_, err := w.db.ExecContext(ctx, `
        DELETE FROM time_slots
        WHERE status = 'past' AND end_time < NOW() - INTERVAL '30 days'`)
	if err != nil {
		logger.Errorf("failed to delete old slots: %v", err)
	}
}

func (w *Workers) generateSlots(ctx context.Context) {
	rows, err := w.db.QueryContext(ctx, `
        SELECT DISTINCT st.venue_id, v.latitude, v.longitude
        FROM schedule_templates st
        JOIN venues v ON v.id = st.venue_id`)
	if err != nil {
		logger.Errorf("failed to get venues for slot generation: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var venueId uuid.UUID
		var lat, lon float64
		if err := rows.Scan(&venueId, &lat, &lon); err != nil {
			logger.Errorf("failed to scan venue: %v", err)
			continue
		}
		timeZone := w.finder.GetTimezoneName(lon, lat)
		if err := w.repos.TimeSlots.GenerateSlotsFromTemplates(ctx, venueId, timeZone); err != nil {
			logger.Errorf("failed to generate slots for venue %s: %v", venueId, err)
		}
	}
}

func (w *Workers) checkMissedVisits(ctx context.Context) {
	rows, _ := w.db.QueryContext(ctx, `
        SELECT user_id FROM bookings
        WHERE status = 'pending'
          AND end_time < NOW() - INTERVAL '1 hour'
          AND payment_status != 'paid'`)

	for rows.Next() {
		var userID uuid.UUID
		rows.Scan(&userID)

		w.db.ExecContext(ctx, `
            UPDATE users SET
                missed_visits_count = missed_visits_count + 1,
                is_blocked = CASE WHEN missed_visits_count + 1 >= 2 THEN true ELSE false END,
                blocked_until = CASE WHEN missed_visits_count + 1 >= 2
                    THEN NOW() + INTERVAL '14 days' ELSE NULL END
            WHERE id = $1`, userID)

	}
}

func (w *Workers) checkCancellation(ctx context.Context) {
	rows, err := w.db.QueryContext(ctx, `
		SELECT user_id
		FROM bookings
		WHERE status = 'cancelled'
		  AND cancelled_by = user_id
		  AND cancelled_at >= NOW() - INTERVAL '7 days'
		GROUP BY user_id
		HAVING COUNT(*) >= 2`)
	if err != nil {
		logger.Errorf("failed to query cancellation abuse: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var userID uuid.UUID
		if err := rows.Scan(&userID); err != nil {
			logger.Errorf("failed to scan user_id: %v", err)
			continue
		}

		_, err := w.db.ExecContext(ctx, `
			UPDATE users SET
				is_blocked = true,
				blocked_until = NOW() + INTERVAL '14 days'
			WHERE id = $1
			  AND (is_blocked = false OR blocked_until < NOW())`,
			userID)
		if err != nil {
			logger.Errorf("failed to block user %s for cancellation abuse: %v", userID, err)
		}
	}
}
