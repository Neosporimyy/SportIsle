package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type TimeSlotRepo struct {
	db *sql.DB
}

func NewTimeSlotRepo(Db *sql.DB) *TimeSlotRepo {
	return &TimeSlotRepo{db: Db}
}

func (r *TimeSlotRepo) GetTimeSlotById(ctx context.Context, slot_id uuid.UUID) (*domain.TimeSlot, error) {
	query := `SELECT id, start_time, end_time, price, status FROM time_slots WHERE id = $1`

	var timeSlot domain.TimeSlot

	err := r.db.QueryRowContext(ctx, query, slot_id).Scan(&timeSlot.Id, &timeSlot.StartTime, &timeSlot.EndTime,
		&timeSlot.Price, &timeSlot.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("time slot")
		}
		return nil, domain.NewInternal(err)
	}
	return &timeSlot, nil
}

func (r *TimeSlotRepo) GetScheduleByVenue(ctx context.Context, venueId uuid.UUID, timeZone string) (*AvailabilityResponse, error) {
	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		loc = time.UTC
	}

	now := time.Now().In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).UTC()
	rangeEnd := todayStart.AddDate(0, 0, 28)

	query := `
		SELECT id, start_time, end_time, price, status
		FROM time_slots
		WHERE venue_id = $1
		  AND start_time >= $2
		  AND start_time < $3
		ORDER BY start_time ASC`

	rows, err := r.db.QueryContext(ctx, query, venueId, todayStart, rangeEnd)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()

	dateMap := map[string][]TimeSlotCell{}
	dateOrder := []string{}

	for rows.Next() {
		var (
			slotID    uuid.UUID
			startTime time.Time
			endTime   time.Time
			price     int
			status    domain.SlotStatus
		)
		if err := rows.Scan(&slotID, &startTime, &endTime, &price, &status); err != nil {
			return nil, domain.NewInternal(err)
		}

		startTime = startTime.In(loc)
		endTime = endTime.In(loc)

		if startTime.Before(now) {
			status = domain.SlotPast
		}

		dateKey := startTime.Format("2006-01-02")
		if _, exists := dateMap[dateKey]; !exists {
			dateOrder = append(dateOrder, dateKey)
		}

		id := slotID
		dateMap[dateKey] = append(dateMap[dateKey], TimeSlotCell{
			StartTime: startTime.Format("15:04"),
			EndTime:   endTime.Format("15:04"),
			Status:    status,
			Price:     price,
			SlotId:    id,
		})
	}
	if err = rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}

	weekdays := map[string]string{
		"Monday": "Понедельник", "Tuesday": "Вторник",
		"Wednesday": "Среда", "Thursday": "Четверг",
		"Friday": "Пятница", "Saturday": "Суббота", "Sunday": "Воскресенье",
	}

	dateGrid := make([]DateColumn, 0, len(dateOrder))
	for _, dateKey := range dateOrder {
		parsed, _ := time.Parse("2006-01-02", dateKey)
		dateGrid = append(dateGrid, DateColumn{
			Date:      dateKey,
			DayOfWeek: weekdays[parsed.Weekday().String()],
			TimeSlots: dateMap[dateKey],
		})
	}

	return &AvailabilityResponse{
		VenueId:        venueId.String(),
		DateGrid:       dateGrid,
		CurrentDate:    now,
		AvailableFrom:  todayStart.Format("2006-01-02"),
		AvailableUntil: rangeEnd.Format("2006-01-02"),
		TimeZone:       timeZone,
	}, nil
}

func (r *TimeSlotRepo) GetTemplatesByVenue(ctx context.Context, venue_id uuid.UUID) ([]TemplateRow, error) {
	query := `SELECT id, day_of_week, start_time, end_time, price
	FROM schedule_templates WHERE venue_id = $1`
	rows, err := r.db.QueryContext(ctx, query, venue_id)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()
	var templates []TemplateRow
	for rows.Next() {
		var template TemplateRow
		var start_time, end_time time.Time
		err := rows.Scan(&template.Id, &template.DayOfWeek, &start_time, &end_time, &template.Price)
		if err != nil {
			return nil, domain.NewInternal(err)
		}
		template.StartTime = start_time.Format("15:04")
		template.EndTime = end_time.Format("15:04")

		templates = append(templates, template)
	}
	if err = rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}
	return templates, nil
}

func (r *TimeSlotRepo) CreateSсhedule(ctx context.Context, input CreateScheduleInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`DELETE FROM schedule_templates WHERE venue_id = $1`, input.VenueId)
	if err != nil {
		return domain.NewInternal(err)
	}

	templateInsert := `
        INSERT INTO schedule_templates (id, venue_id, day_of_week, start_time, end_time, price)
        VALUES ($1, $2, $3, $4, $5, $6)`

	for _, t := range input.Templates {
		_, err = tx.ExecContext(ctx, templateInsert,
			uuid.New(), input.VenueId, t.DayOfWeek, t.StartTime, t.EndTime, t.Price,
		)
		if err != nil {
			return domain.NewInternal(err)
		}
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT id, day_of_week, start_time, end_time, price 
         FROM schedule_templates WHERE venue_id = $1`, input.VenueId)
	if err != nil {
		return domain.NewInternal(err)
	}
	defer rows.Close()

	var templates []TemplateWithTime
	for rows.Next() {
		var t TemplateWithTime
		if err := rows.Scan(&t.Id, &t.DayOfWeek, &t.StartTime, &t.EndTime, &t.Price); err != nil {
			return domain.NewInternal(err)
		}
		templates = append(templates, t)
	}

	loc, err := time.LoadLocation(input.TimeZone)
	if err != nil {
		loc = time.UTC
	}

	now := time.Now().In(loc)
	todayMidnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	slotInsert := `
        INSERT INTO time_slots (id, venue_id, template_id, start_time, end_time, price, status)
        VALUES ($1, $2, $3, $4, $5, $6, 'available')
        ON CONFLICT (venue_id, start_time) DO NOTHING`

	for day := 0; day < 28; day++ {
		slotDate := todayMidnight.AddDate(0, 0, day)

		goWeekday := int(slotDate.Weekday())
		myWeekday := goWeekday
		if myWeekday == 0 {
			myWeekday = 7
		}

		for _, t := range templates {
			if t.DayOfWeek != myWeekday {
				continue
			}

			start := time.Date(
				slotDate.Year(), slotDate.Month(), slotDate.Day(),
				t.StartTime.Hour(), t.StartTime.Minute(), 0, 0,
				loc,
			)
			end := time.Date(
				slotDate.Year(), slotDate.Month(), slotDate.Day(),
				t.EndTime.Hour(), t.EndTime.Minute(), 0, 0,
				loc,
			)

			for start.Before(end) {
				slotEnd := start.Add(30 * time.Minute)
				_, err := tx.ExecContext(ctx, slotInsert,
					uuid.New(), input.VenueId, t.Id,
					start.UTC(),
					slotEnd.UTC(),
					t.Price,
				)
				if err != nil {
					return domain.NewInternal(err)
				}
				start = slotEnd
			}
		}
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE venues SET price_per_half_hour = $2 WHERE id = $1`,
		input.VenueId, input.MinPrice)
	if err != nil {
		return domain.NewInternal(err)
	}

	return tx.Commit()
}

func (r *TimeSlotRepo) GenerateSlotsFromTemplates(ctx context.Context, venueId uuid.UUID, timeZone string) error {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, day_of_week, start_time, end_time, price 
         FROM schedule_templates WHERE venue_id = $1`, venueId)
	if err != nil {
		return domain.NewInternal(err)
	}
	defer rows.Close()

	var templates []TemplateWithTime
	for rows.Next() {
		var t TemplateWithTime
		if err := rows.Scan(&t.Id, &t.DayOfWeek, &t.StartTime, &t.EndTime, &t.Price); err != nil {
			return domain.NewInternal(err)
		}
		templates = append(templates, t)
	}

	if len(templates) == 0 {
		return nil
	}

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		loc = time.UTC
	}

	now := time.Now().In(loc)
	todayMidnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.NewInternal(err)
	}
	defer tx.Rollback()

	slotInsert := `
        INSERT INTO time_slots (id, venue_id, template_id, start_time, end_time, price, status)
        VALUES ($1, $2, $3, $4, $5, $6, 'available')
        ON CONFLICT (venue_id, start_time) DO NOTHING`

	for day := 0; day < 28; day++ {
		slotDate := todayMidnight.AddDate(0, 0, day)
		goWeekday := int(slotDate.Weekday())
		myWeekday := goWeekday
		if myWeekday == 0 {
			myWeekday = 7
		}

		for _, t := range templates {
			if t.DayOfWeek != myWeekday {
				continue
			}
			start := time.Date(slotDate.Year(), slotDate.Month(), slotDate.Day(),
				t.StartTime.Hour(), t.StartTime.Minute(), 0, 0, loc)
			end := time.Date(slotDate.Year(), slotDate.Month(), slotDate.Day(),
				t.EndTime.Hour(), t.EndTime.Minute(), 0, 0, loc)

			for start.Before(end) {
				slotEnd := start.Add(30 * time.Minute)
				_, err := tx.ExecContext(ctx, slotInsert,
					uuid.New(), venueId, t.Id,
					start.UTC(), slotEnd.UTC(), t.Price)
				if err != nil {
					return domain.NewInternal(err)
				}
				start = slotEnd
			}
		}
	}
	return tx.Commit()
}
