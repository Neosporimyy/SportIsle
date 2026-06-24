package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type BookingRepo struct {
	db *sql.DB
}

func NewBookingRepo(Db *sql.DB) *BookingRepo {
	return &BookingRepo{db: Db}
}

func (r *BookingRepo) GetMyBookings(ctx context.Context, user_id uuid.UUID, page int) ([]ResponseMyBookings, int, error) {
	const limit = 10
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	var total int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bookings WHERE user_id = $1`, user_id).Scan(&total)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}

	query := `SELECT b.id, b.venue_name, av.city, av.street, av.house_number, av.floor, b.start_time, b.end_time, b.total_price, b.status,
	f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height, f.uploaded_by, f.uploaded_at
	FROM bookings b
	JOIN venues v ON v.id = b.venue_id
	JOIN files f ON f.id = v.cover_image_id
	JOIN address_venue av ON av.id = v.address_id
	WHERE user_id=$1
	ORDER BY b.created_at DESC
	LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, user_id, limit, offset)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	defer rows.Close()

	var bookings []ResponseMyBookings
	for rows.Next() {
		var b ResponseMyBookings
		err := rows.Scan(&b.Id, &b.VenueName, &b.City, &b.Street, &b.HouseNumber, &b.Floor,
			&b.StartTime, &b.EndTime, &b.TotalPrice, &b.Status, &b.CoverImage.ID, &b.CoverImage.Name,
			&b.CoverImage.Path, &b.CoverImage.Type, &b.CoverImage.ContentType, &b.CoverImage.Size, &b.CoverImage.Width, &b.CoverImage.Height, &b.CoverImage.UploadedBy, &b.CoverImage.UploadedAt)
		if err != nil {
			return nil, 0, domain.NewInternal(err)
		}
		bookings = append(bookings, b)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	return bookings, total, nil
}

func (r *BookingRepo) GetBookingsByOwner(ctx context.Context, ownerId uuid.UUID, filters BookingFilters) ([]ResponseBookings, int, error) {
	query := `SELECT b.id, u.name, u.phone, v.name,
	f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height, f.uploaded_by, f.uploaded_at,
	b.booking_number, b.start_time, b.end_time, b.status, b.payment_status, b.total_price, b.created_at`
	countQuery := `SELECT COUNT(*)`
	fromWhere := ` FROM bookings b
	JOIN users u ON u.id = b.user_id
	JOIN venues v ON v.id = b.venue_id
	LEFT JOIN files f ON f.id = u.photo_id
	WHERE v.owner_id = $1`

	args := []interface{}{ownerId}
	argCounter := 2

	if filters.VenueId != nil {
		fromWhere += fmt.Sprintf(" AND b.venue_id = $%d", argCounter)
		args = append(args, *filters.VenueId)
		argCounter++
	}

	if filters.Status != nil {
		fromWhere += fmt.Sprintf(" AND b.status = $%d", argCounter)
		args = append(args, *filters.Status)
		argCounter++
	}

	switch filters.SortDateBy {
	case SortByToday:
		fromWhere += " AND b.created_at >= CURRENT_DATE AND b.created_at < CURRENT_DATE + INTERVAL '1 day'"

	case SortByWeek:
		fromWhere += " AND b.created_at >= NOW() - INTERVAL '7 days'"

	case SortByMonth:
		fromWhere += " AND b.created_at >= NOW() - INTERVAL '30 days'"

	default:
		fromWhere += ""
	}

	orderBy := " ORDER BY b.created_at DESC"

	page := filters.Page
	if page < 1 {
		page = 1
	}

	limit := 10
	offset := (page - 1) * limit

	pagination := fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCounter, argCounter+1)
	args = append(args, limit, offset)

	fullQuery := query + fromWhere + orderBy + pagination

	rows, err := r.db.QueryContext(ctx, fullQuery, args...)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	defer rows.Close()

	var (
		fileId          *uuid.UUID
		fileName        *string
		filePath        *string
		fileType        *domain.FileType
		fileContentType *string
		fileSize        *float64
		fileWidth       *int
		fileHeight      *int
		fileUploadedBy  *uuid.UUID
		fileUploadedAt  *time.Time
	)

	var bookings []ResponseBookings
	for rows.Next() {
		var b ResponseBookings
		if err := rows.Scan(
			&b.Id, &b.UserName, &b.Phone, &b.VenueName,
			&fileId, &fileName, &filePath, &fileType, &fileContentType, &fileSize, &fileWidth, &fileHeight, &fileUploadedBy, &fileUploadedAt,
			&b.BookingNumber, &b.StartTime, &b.EndTime, &b.Status, &b.TotalPrice, &b.CreatedAt,
		); err != nil {
			return nil, 0, domain.NewInternal(err)
		}

		if fileId != nil {
			photo := &domain.File{
				ID:          *fileId,
				Name:        *fileName,
				Path:        *filePath,
				Type:        *fileType,
				ContentType: *fileContentType,
				Size:        *fileSize,
				Width:       *fileWidth,
				Height:      *fileHeight,
				UploadedBy:  *fileUploadedBy,
				UploadedAt:  *fileUploadedAt,
			}
			b.Photo = photo
		}
		bookings = append(bookings, b)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, domain.NewInternal(err)
	}

	var total int
	countArgs := args[:len(args)-2]
	if err = r.db.QueryRowContext(ctx, countQuery+fromWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	return bookings, total, nil
}

func (r *BookingRepo) GetBookingById(ctx context.Context, booking_id uuid.UUID) (*domain.Booking, error) {
	query := `SELECT id, user_id, user_email, venue_id, total_price, status
	FROM bookings WHERE id = $1`

	var booking domain.Booking

	err := r.db.QueryRowContext(ctx, query, booking_id).Scan(&booking.ID, &booking.UserID,
		&booking.UserEmail, &booking.VenueID, &booking.TotalPrice, &booking.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("booking")
		}
		return nil, domain.NewInternal(err)
	}
	return &booking, nil
}

func (r *BookingRepo) GetDetailsBooking(ctx context.Context, booking_id uuid.UUID) (*ResponseDetailsBookings, error) {
	query := `SELECT b.id, u.name, u.phone, u.email, b.number_of_participants,
	b.venue_name, av.city, av.street, av.house_number, av.floor, b.start_time, b.end_time,
	b.duration, b.booking_number, b.total_price, b.status, b.payment_status, b.created_at
	FROM bookings b LEFT JOIN users u ON u.id = b.user_id
	LEFT JOIN venues v ON v.id = b.venue_id
	LEFT JOIN address_venue av ON av.id = v.address_id
	WHERE b.id = $1`

	var b ResponseDetailsBookings
	err := r.db.QueryRowContext(ctx, query, booking_id).Scan(
		&b.Id, &b.UserName, &b.Phone, &b.Email,
		&b.NumberOfParticipants, &b.VenueName, &b.City, &b.Street,
		&b.HouseNumber, &b.Floor, &b.StartTime, &b.EndTime,
		&b.Duration, &b.BookingNumber, &b.TotalPrice, &b.Status, &b.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("booking")
		}
		return nil, domain.NewInternal(err)
	}
	err = r.db.QueryRowContext(ctx, `SELECT b.cancel_reason, u.name, b.Cancelled_at
	FROM bookings b LEFT JOIN users u ON u.id = b.cancelled_by
	WHERE b.id = $1`, booking_id).Scan(
		&b.CancelReason, &b.CancelledBy, &b.CancelledAt,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, domain.NewInternal(err)
	}
	return &b, nil
}

func (r *BookingRepo) GetMyActivity(ctx context.Context, user_id uuid.UUID) (int, int, error) {
	now := time.Now()
	thisMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	var all_bookings int
	var bookingForThisMonth int

	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bookings WHERE status = 'completed' AND user_id = $1`,
		user_id,
	).Scan(&all_bookings)
	if err != nil {
		return 0, 0, domain.NewInternal(err)
	}

	err = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bookings WHERE created_at >= $2 AND created_at <= NOW() AND status = 'completed' AND user_id = $1`,
		user_id, thisMonthStart,
	).Scan(&bookingForThisMonth)
	if err != nil {
		return 0, 0, domain.NewInternal(err)
	}

	return all_bookings, bookingForThisMonth, nil
}

func (r *BookingRepo) GetStatistics(ctx context.Context, venueID uuid.UUID) (*VenueStatistics, error) {
	now := time.Now()
	thisMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	lastMonthStart := thisMonthStart.AddDate(0, -1, 0)
	lastMonthEnd := thisMonthStart

	var stats VenueStatistics

	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_price), 0)
		FROM bookings
		WHERE venue_id = $1
		  AND payment_status = 'paid'
		  AND created_at >= $2`,
		venueID, thisMonthStart,
	).Scan(&stats.RevenueThisMonth)
	if err != nil {
		return nil, domain.NewInternal(err)
	}

	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_price), 0)
		FROM bookings
		WHERE venue_id = $1
		  AND payment_status = 'paid'
		  AND created_at >= $2 AND created_at < $3`,
		venueID, lastMonthStart, lastMonthEnd,
	).Scan(&stats.RevenueLastMonth)
	if err != nil {
		return nil, domain.NewInternal(err)
	}

	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_price), 0)
		FROM bookings
		WHERE venue_id = $1 AND payment_status = 'paid'`,
		venueID,
	).Scan(&stats.RevenueTotal)
	if err != nil {
		return nil, domain.NewInternal(err)
	}

	err = r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status != 'cancelled'),
			COUNT(*) FILTER (WHERE status = 'cancelled')
		FROM bookings
		WHERE venue_id = $1 AND created_at >= $2`,
		venueID, thisMonthStart,
	).Scan(&stats.BookingsThisMonth, &stats.CancelledThisMonth)
	if err != nil {
		return nil, domain.NewInternal(err)
	}

	var popularDay *string
	err = r.db.QueryRowContext(ctx, `
		SELECT TO_CHAR(start_time, 'Day')
		FROM bookings
		WHERE venue_id = $1 AND status != 'cancelled'
		GROUP BY TO_CHAR(start_time, 'Day')
		ORDER BY COUNT(*) DESC
		LIMIT 1`,
		venueID,
	).Scan(&popularDay)
	if err != nil && err != sql.ErrNoRows {
		return nil, domain.NewInternal(err)
	}
	if popularDay != nil {
		days := map[string]string{
			"Monday":    "Понедельник",
			"Tuesday":   "Вторник",
			"Wednesday": "Среда",
			"Thursday":  "Четверг",
			"Friday":    "Пятница",
			"Saturday":  "Суббота",
			"Sunday":    "Воскресенье",
		}
		trimmed := strings.TrimSpace(*popularDay)
		if ru, ok := days[trimmed]; ok {
			stats.PopularDayOfWeek = ru
		} else {
			stats.PopularDayOfWeek = trimmed
		}
	}

	var totalSlots, bookedSlots int
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status != 'past'),
			COUNT(*) FILTER (WHERE status = 'booked')
		FROM time_slots
		WHERE venue_id = $1
		  AND start_time >= $2`,
		venueID, thisMonthStart,
	).Scan(&totalSlots, &bookedSlots)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	if totalSlots > 0 {
		stats.OccupancyRatePercent = math.Round(float64(bookedSlots)/float64(totalSlots)*100*10) / 10
	}

	return &stats, nil
}

func (r *BookingRepo) CreateBooking(ctx context.Context, input CreateBookingInput) (*domain.Booking, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer tx.Rollback()

	query := `
		SELECT id, venue_id, start_time, end_time, price, status
		FROM time_slots
		WHERE id = ANY($1)
		ORDER BY start_time ASC
		FOR UPDATE`

	rows, err := tx.QueryContext(ctx, query, pq.Array(input.TimeSlotIDs))
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()

	type slotRow struct {
		ID        uuid.UUID
		VenueID   uuid.UUID
		StartTime time.Time
		EndTime   time.Time
		Price     int
		Status    domain.SlotStatus
	}

	var slots []slotRow
	for rows.Next() {
		var s slotRow
		if err := rows.Scan(&s.ID, &s.VenueID, &s.StartTime, &s.EndTime, &s.Price, &s.Status); err != nil {
			return nil, domain.NewInternal(err)
		}
		slots = append(slots, s)
	}
	if err = rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}

	if len(slots) != len(input.TimeSlotIDs) {
		return nil, domain.NewNotFound("one or more time slots")
	}

	totalPrice := 0
	for _, s := range slots {
		if s.VenueID != input.VenueID {
			return nil, domain.NewValidation("slot does not belong to this venue")
		}
		if s.Status != domain.SlotAvailable {
			return nil, domain.NewConflict("one or more slots are already booked")
		}
		totalPrice += s.Price
	}

	var venueName string
	err = tx.QueryRowContext(ctx, `SELECT name FROM venues WHERE id = $1`, input.VenueID).Scan(&venueName)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("venue")
		}
		return nil, domain.NewInternal(err)
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE time_slots SET status = 'booked', booked_at = NOW() WHERE id = ANY($1)`,
		pq.Array(input.TimeSlotIDs),
	)
	if err != nil {
		return nil, domain.NewInternal(err)
	}

	startTime := slots[0].StartTime
	endTime := slots[len(slots)-1].EndTime
	duration := int(endTime.Sub(startTime).Minutes())

	booking := domain.Booking{
		ID:                   uuid.New(),
		UserID:               input.UserID,
		UserEmail:            input.UserEmail,
		NumberOfParticipants: input.NumberOfParticipants,
		VenueID:              input.VenueID,
		VenueName:            venueName,
		StartTime:            startTime,
		EndTime:              endTime,
		Duration:             duration,
		TimeSlotIds:          input.TimeSlotIDs,
		TotalPrice:           totalPrice,
		BookingNumber:        generateBookingNumber(),
		Status:               domain.BookingPending,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO bookings (
			id, user_id, user_email, number_of_participants, venue_id, venue_name, start_time, end_time,
			duration,time_slot_ids, total_price, booking_number,
			status, payment_status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12,
			$13, $14, $15, $16
		)`,
		booking.ID, booking.UserID, booking.UserEmail, booking.NumberOfParticipants, booking.VenueID, booking.VenueName,
		booking.StartTime, booking.EndTime, booking.Duration,
		pq.Array(booking.TimeSlotIds), booking.TotalPrice, booking.BookingNumber,
		booking.Status, booking.CreatedAt, booking.UpdatedAt,
	)
	if err != nil {
		return nil, domain.NewInternal(err)
	}

	if err = tx.Commit(); err != nil {
		return nil, domain.NewInternal(err)
	}

	return &booking, nil
}

func (r *BookingRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error {
	query := `UPDATE bookings SET status = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, status)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *BookingRepo) ConfirmBooking(ctx context.Context, booling_id uuid.UUID) error {
	query := `UPDATE bookings SET status = 'confirmed', payment_status = 'paid' WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, booling_id)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *BookingRepo) CancelBooking(ctx context.Context, bookingID uuid.UUID, cancelledBy uuid.UUID, reason string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.NewInternal(err)
	}
	defer tx.Rollback()

	var booking domain.Booking
	err = tx.QueryRowContext(ctx, `
		SELECT id, status, time_slot_ids FROM bookings WHERE id = $1 FOR UPDATE`,
		bookingID,
	).Scan(&booking.ID, &booking.Status, pq.Array(&booking.TimeSlotIds))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.NewNotFound("booking")
		}
		return domain.NewInternal(err)
	}

	if booking.Status == domain.BookingCancelled {
		return domain.NewConflict("booking is already cancelled")
	}
	if booking.Status == domain.BookingCompleted {
		return domain.NewConflict("cannot cancel a completed booking")
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE bookings 
		SET status = 'cancelled', 
		    cancel_reason = $2, 
		    cancelled_by = $3, 
		    cancelled_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1`,
		bookingID, reason, cancelledBy,
	)
	if err != nil {
		return domain.NewInternal(err)
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE time_slots 
		SET status = 'available', booked_at = NULL
		WHERE id = ANY($1)`,
		pq.Array(booking.TimeSlotIds),
	)
	if err != nil {
		return domain.NewInternal(err)
	}

	return tx.Commit()
}

func (r *BookingRepo) CountActiveBookingsByUser(ctx context.Context, user_id uuid.UUID) (int, error) {
	var active_bookings int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bookings WHERE status = 'pending' AND user_id = $1`, user_id).Scan(&active_bookings)
	if err != nil {
		return 0, domain.NewInternal(err)
	}

	return active_bookings, nil
}

func (r *BookingRepo) CountCancelledBookingsByUserInWeek(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bookings
		WHERE user_id = $1
		  AND cancelled_by = $1
		  AND status = 'cancelled'
		  AND cancelled_at >= NOW() - INTERVAL '7 days'`,
		userID).Scan(&count)
	if err != nil {
		return 0, domain.NewInternal(err)
	}
	return count, nil
}

func generateBookingNumber() string {
	suffix := strings.ToUpper(uuid.New().String()[:4])
	return fmt.Sprintf("BK-%s-%s", time.Now().Format("20060102"), suffix)
}
