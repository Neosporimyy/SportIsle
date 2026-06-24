package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type VenueRepo struct {
	db *sql.DB
}

func NewVenueRepo(Db *sql.DB) *VenueRepo {
	return &VenueRepo{db: Db}
}

func (r *VenueRepo) GetAllDetailsVenue(ctx context.Context, venueID uuid.UUID) (*ResponseDetailsVenue, error) {
	query := `
		SELECT 
			v.id, v.owner_id, v.name, v.description, 
			v.latitude, v.longitude, v.phone, v.sport_types,
			v.cloakroom, v.stands, v.shower, v.lighting, v.parking, v.inventory,
			v.price_per_half_hour, v.length, v.width, v.height,
			v.surface, v.capacity, v.is_indoor, v.status,
			v.average_rating, v.rating_infrastructure, v.rating_staff, v.rating_surface,
			v.number_of_reviews,

			a.id, a.city, a.street, a.house_number, a.floor,

			cifile.id, cifile.name, cifile.path, cifile.type, cifile.content_type, cifile.size, cifile.width, cifile.height, cifile.uploaded_by, cifile.uploaded_at,

			vfile.id, vfile.name, vfile.path, vfile.type, vfile.content_type, vfile.size, vfile.width, vfile.height, vfile.duration, vfile.uploaded_by, vfile.uploaded_at
		FROM venues v
		LEFT JOIN files cifile ON cifile.id = v.cover_image_id
		LEFT JOIN address_venue a ON a.id = v.address_id
		LEFT JOIN files vfile ON vfile.id = v.video_id
		WHERE v.id = $1`

	var venue ResponseDetailsVenue
	var sportTypes []string

	var (
		ciFileId          uuid.UUID
		ciFileName        string
		ciFilePath        string
		ciFileType        domain.FileType
		cifileContentType string
		ciFileSize        float64
		cifileWidth       int
		cifileHeight      int
		ciFileUploadedBy  uuid.UUID
		ciFileUploadedAt  time.Time
	)
	var (
		AddressId          uuid.UUID
		AddressCity        string
		AddressStreet      string
		AddressHouseNumber string
		AddressFloor       *string
	)

	var (
		vFileId          *uuid.UUID
		vFileName        *string
		vFilePath        *string
		vFileType        *domain.FileType
		vFileContentType *string
		vFileSize        *float64
		vfileWidth       *int
		vfileHeight      *int
		vfileDuration    *float64
		vFileUploadedBy  *uuid.UUID
		vFileUploadedAt  *time.Time
	)

	err := r.db.QueryRowContext(ctx, query, venueID).Scan(
		&venue.ID, &venue.OwnerID, &venue.Name, &venue.Description,
		&venue.Latitude, &venue.Longitude, &venue.Phone, pq.Array(&sportTypes),
		&venue.Facilities.CloakRoom, &venue.Facilities.Stands, &venue.Facilities.Shower,
		&venue.Facilities.Lighting, &venue.Facilities.Parking, &venue.Facilities.Inventory,
		&venue.PricePerHalfHour, &venue.Dimensions.Length, &venue.Dimensions.Width, &venue.Dimensions.Height,
		&venue.Surface, &venue.Capacity, &venue.IsIndoor, &venue.Status,
		&venue.RatingAVG, &venue.RatingInfrastructureAVG, &venue.RatingStaffAVG, &venue.RatingSurfaceAVG,
		&venue.NumberOfReviews,

		&AddressId, &AddressCity, &AddressStreet, &AddressHouseNumber, &AddressFloor,

		&ciFileId, &ciFileName, &ciFilePath, &ciFileType, &cifileContentType, &ciFileSize, &cifileWidth, &cifileHeight, &ciFileUploadedBy, &ciFileUploadedAt,

		&vFileId, &vFileName, &vFilePath, &vFileType, &vFileContentType, &vFileSize, &vfileWidth, &vfileHeight, &vfileDuration, &vFileUploadedBy, &vFileUploadedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {

			return nil, domain.NewNotFound("venue")
		}
		return nil, domain.NewInternal(err)
	}

	venue.City = AddressCity
	venue.Street = AddressStreet
	venue.HouseNumber = AddressHouseNumber
	venue.Floor = AddressFloor

	venue.SportTypes = make([]domain.SportType, len(sportTypes))
	for i, s := range sportTypes {
		venue.SportTypes[i] = domain.SportType(s)
	}

	venue.CoverImageId = ciFileId
	venue.CoverImage = domain.File{
		ID:          ciFileId,
		Name:        ciFileName,
		Path:        ciFilePath,
		Type:        ciFileType,
		ContentType: cifileContentType,
		Size:        ciFileSize,
		Width:       cifileWidth,
		Height:      cifileHeight,
		UploadedBy:  ciFileUploadedBy,
		UploadedAt:  ciFileUploadedAt,
	}

	if vFileId != nil {
		venue.VideoId = vFileId
		venue.Video = &domain.File{
			ID:          *vFileId,
			Name:        *vFileName,
			Path:        *vFilePath,
			Type:        *vFileType,
			ContentType: *vFileContentType,
			Size:        *vFileSize,
			Width:       *vfileWidth,
			Height:      *vfileHeight,
			Duration:    vfileDuration,
			UploadedBy:  *vFileUploadedBy,
			UploadedAt:  *vFileUploadedAt,
		}
	}

	imagesQuery := `
		SELECT f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height, f.uploaded_by, f.uploaded_at
		FROM venue_images vi
		JOIN files f ON f.id = vi.file_id
		WHERE vi.venue_id = $1`

	rows, err := r.db.QueryContext(ctx, imagesQuery, venueID)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var img domain.File
		if err := rows.Scan(
			&img.ID, &img.Name, &img.Path, &img.Type, &img.ContentType,
			&img.Size, &img.Width, &img.Height, &img.UploadedBy, &img.UploadedAt,
		); err != nil {
			return nil, domain.NewInternal(err)
		}
		venue.Images = append(venue.Images, img)
	}
	if err = rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}

	return &venue, nil
}

func (r *VenueRepo) GetVenuesWithFilters(ctx context.Context, filters VenueFilters) ([]ResponseVenue, int, error) {
	query := `
		SELECT v.id, v.name, v.price_per_half_hour, v.latitude, v.longitude, v.surface, v.average_rating, v.number_of_reviews,

		av.city,  av.street, av.house_number, av.floor,

		cifile.id, cifile.name, cifile.path, cifile.type, cifile.content_type, cifile.size, cifile.width, cifile.height, cifile.uploaded_by, cifile.uploaded_at`

	countQuery := `SELECT COUNT(*)`
	fromWhere := ` FROM venues v
    LEFT JOIN files cifile ON cifile.id = v.cover_image_id
    LEFT JOIN address_venue av ON av.id = v.address_id
    WHERE v.status = 'active' AND av.city = $1`

	args := []interface{}{}

	args = append(args, filters.City)
	argCounter := 2

	if len(filters.SportType) > 0 {
		placeholders := []string{}
		for _, st := range filters.SportType {
			placeholders = append(placeholders, fmt.Sprintf("$%d", argCounter))
			args = append(args, st)
			argCounter++
		}
		fromWhere += fmt.Sprintf(" AND v.sport_types && ARRAY[%s]::sport_type[]", strings.Join(placeholders, ","))
	}

	if filters.MinPrice != nil {
		fromWhere += fmt.Sprintf(" AND v.price_per_half_hour >= $%d", argCounter)
		args = append(args, *filters.MinPrice)
		argCounter++
	}

	if filters.MaxPrice != nil {
		fromWhere += fmt.Sprintf(" AND v.price_per_half_hour <= $%d", argCounter)
		args = append(args, *filters.MaxPrice)
		argCounter++
	}

	if filters.IsIndoor != nil {
		fromWhere += fmt.Sprintf(" AND v.is_indoor = $%d", argCounter)
		args = append(args, *filters.IsIndoor)
		argCounter++
	}

	if filters.RatingMin != nil {
		fromWhere += fmt.Sprintf(" AND v.average_rating >= $%d", argCounter)
		args = append(args, *filters.RatingMin)
		argCounter++
	}

	if filters.Surface != nil && *filters.Surface != "" {
		fromWhere += fmt.Sprintf(" AND v.surface = $%d", argCounter)
		args = append(args, *filters.Surface)
		argCounter++
	}

	if len(filters.Facilities) > 0 {
		cond := map[string]bool{}
		for _, f := range filters.Facilities {
			if f.Parking {
				cond["v.parking"] = true
			}
			if f.CloakRoom {
				cond["v.cloakroom"] = true
			}
			if f.Stands {
				cond["v.stands"] = true
			}
			if f.Shower {
				cond["v.shower"] = true
			}
			if f.Lighting {
				cond["v.lighting"] = true
			}
			if f.Inventory {
				cond["v.inventory"] = true
			}
		}
		if len(cond) > 0 {
			for col := range cond {
				fromWhere += fmt.Sprintf(" AND %s = true", col)
			}
		}
	}

	orderBy := " ORDER BY "
	switch filters.SortBy {
	case SortByPriceAsc:
		orderBy += "v.price_per_half_hour ASC"
	case SortByPriceDesc:
		orderBy += "v.price_per_half_hour DESC"
	case SortByRating:
		orderBy += "v.average_rating DESC, v.number_of_reviews DESC"
	default:
		orderBy += "v.created_at DESC"
	}

	page := filters.Page
	if page < 1 {
		page = 1
	}

	limit := 15
	offset := (page - 1) * limit

	pagination := fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCounter, argCounter+1)
	args = append(args, limit, offset)

	fullQuery := query + fromWhere + orderBy + pagination

	rows, err := r.db.QueryContext(ctx, fullQuery, args...)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	defer rows.Close()

	var venues []ResponseVenue
	for rows.Next() {
		var v ResponseVenue
		var cover domain.File
		err := rows.Scan(
			&v.Id, &v.Name, &v.PricePerHalfHour, &v.Latitude, &v.Longitude, &v.Surface, &v.Rating,
			&v.NumberOfReviews, &v.City, &v.Street, &v.HouseNumber, &v.Floor, &cover.ID, &cover.Name,
			&cover.Path, &cover.Type, &cover.ContentType, &cover.Size, &cover.Width, &cover.Height, &cover.UploadedBy, &cover.UploadedAt,
		)
		if err != nil {
			return nil, 0, domain.NewInternal(err)
		}
		v.CoverImage = cover
		venues = append(venues, v)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, domain.NewInternal(err)
	}

	var total int
	countArgs := args[:len(args)-2]
	if err = r.db.QueryRowContext(ctx, countQuery+fromWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	return venues, total, nil
}

func (r *VenueRepo) GetCitiesOfActiveVenues(ctx context.Context) ([]CityItem, error) {
	query := `
    SELECT DISTINCT ON (a.city) a.id, a.city, a.city_latitude, a.city_longitude 
    FROM address_venue a
    LEFT JOIN venues v ON v.address_id = a.id
    WHERE v.status = 'active'
    ORDER BY a.city`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()

	var cities []CityItem
	for rows.Next() {
		var item CityItem
		err := rows.Scan(&item.Id, &item.City, &item.CityLatitude, &item.CityLongitude)
		if err != nil {
			return nil, domain.NewInternal(err)
		}
		cities = append(cities, item)
	}
	if err = rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}
	return cities, nil
}

func (r *VenueRepo) GetVenuesForAdmin(ctx context.Context, filter VenueStatusFilter) ([]ResponseVenues, int, error) {
	query := `SELECT v.id, v.name, u.name, v.status, v.created_at,
	f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height,
	f.uploaded_by, f.uploaded_at`
	from := ` FROM venues v 
	JOIN files f ON f.id = v.cover_image_id
	JOIN users u ON u.id = v.owner_id`
	countQuery := `SELECT COUNT(*)`

	conds := []string{}
	args := []interface{}{}
	argCounter := 1

	if filter.Status != nil {
		conds = append(conds, fmt.Sprintf("v.status = $%d", argCounter))
		args = append(args, *filter.Status)
		argCounter++
	}

	switch filter.SortDateBy {
	case SortByToday:
		conds = append(conds, "v.created_at >= CURRENT_DATE", "v.created_at < CURRENT_DATE + INTERVAL '1 day'")

	case SortByWeek:
		conds = append(conds, "v.created_at >= NOW() - INTERVAL '7 days'")

	case SortByMonth:
		conds = append(conds, "v.created_at >= NOW() - INTERVAL '30 days'")

	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)

	page := filter.Page
	if page < 1 {
		page = 1
	}
	const limit = 12
	offset := (page - 1) * limit

	pagination := fmt.Sprintf(" ORDER BY v.created_at DESC LIMIT $%d OFFSET $%d", argCounter, argCounter+1)
	args = append(args, limit, offset)

	fullQuery := query + from + where + pagination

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
		fileHeiht       *int
		fileUploadedBy  *uuid.UUID
		fileUploadedAt  *time.Time
	)

	var venues []ResponseVenues
	for rows.Next() {
		var v ResponseVenues
		if err := rows.Scan(&v.Id, &v.VenueName, &v.OwnerName, &v.Status, &v.CreatedAt,
			&fileId, &fileName, &filePath, &fileType, &fileContentType, &fileSize, &fileWidth,
			&fileHeiht, &fileUploadedBy, &fileUploadedAt); err != nil {
			return nil, 0, domain.NewInternal(err)
		}
		if fileId != nil {
			coverImage := &domain.File{
				ID:          *fileId,
				Name:        *fileName,
				Path:        *filePath,
				Type:        *fileType,
				ContentType: *fileContentType,
				Size:        *fileSize,
				Width:       *fileWidth,
				Height:      *fileHeiht,
				UploadedBy:  *fileUploadedBy,
				UploadedAt:  *fileUploadedAt,
			}
			v.CoverImage = *coverImage
		}
		venues = append(venues, v)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, domain.NewInternal(err)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, countQuery+from+where, countArgs...).Scan(&total); err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	return venues, total, nil
}

func (r *VenueRepo) GetMyVenues(ctx context.Context, id_owner uuid.UUID) ([]ReponseMyVenue, error) {
	query := `
	SELECT v.id, v.name, av.city, av.street, av.house_number, av.floor, 
	v.price_per_half_hour, v.status, v.average_rating, v.number_of_reviews, v.owner_id,
	f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height, f.uploaded_by, f.uploaded_at
	FROM venues v 
	LEFT JOIN address_venue av ON av.id = v.address_id
	LEFT JOIN files f ON f.id = v.cover_image_id
	WHERE owner_id = $1`
	rows, err := r.db.QueryContext(ctx, query, id_owner)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()

	var (
		fId          uuid.UUID
		fName        string
		fPath        string
		fType        domain.FileType
		fContentType string
		fSize        float64
		fWidth       int
		fHeight      int
		fUploadedBy  uuid.UUID
		fUploadedAt  time.Time
	)

	var venues []ReponseMyVenue
	for rows.Next() {
		var venue ReponseMyVenue
		err := rows.Scan(&venue.Id, &venue.Name, &venue.City, &venue.Street, &venue.HouseNumber, &venue.Floor,
			&venue.Price, &venue.Status, &venue.Rating, &venue.NumberOfReviews, &venue.OwnerId,
			&fId, &fName, &fPath, &fType, &fContentType, &fSize, &fWidth, &fHeight, &fUploadedBy, &fUploadedAt)
		if err != nil {
			return nil, domain.NewInternal(err)
		}

		venue.CoverImage = domain.File{
			ID:          fId,
			Name:        fName,
			Path:        fPath,
			Type:        fType,
			ContentType: fContentType,
			Size:        fSize,
			Width:       fWidth,
			Height:      fHeight,
			UploadedBy:  fUploadedBy,
			UploadedAt:  fUploadedAt,
		}

		venues = append(venues, venue)
	}

	if err = rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}
	return venues, nil
}

func (r *VenueRepo) CreateVenue(ctx context.Context, venue VenueInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.NewInternal(err)
	}
	defer tx.Rollback()

	qeuryAddressVenue := `INSERT INTO address_venue (id, city, street, house_number, floor, city_latitude, city_longitude) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err = tx.ExecContext(ctx, qeuryAddressVenue, venue.AddressId, venue.City, venue.Street, venue.HouseNumber, venue.Floor, venue.CityLatitude, venue.CityLongitude)
	if err != nil {
		return domain.NewInternal(err)
	}

	queryVenue := `
		INSERT INTO venues (
			id, owner_id, name, description, address_id,
			latitude, longitude, phone, sport_types,
			cloakroom, stands, shower, lighting, parking, inventory,
			cover_image_id, video_id,length, width, height, surface, capacity, is_indoor, status, created_at
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,
			$13,$14,$15,$16,$17,$18,$19,$20,$21,
			$22,$23,$24,$25
		)`

	_, err = tx.ExecContext(ctx, queryVenue,
		venue.ID, venue.OwnerID, venue.Name, venue.Description, venue.AddressId,
		venue.Latitude, venue.Longitude, venue.Phone, pq.Array(venue.SportTypes),
		venue.Facilities.CloakRoom, venue.Facilities.Stands, venue.Facilities.Shower,
		venue.Facilities.Lighting, venue.Facilities.Parking, venue.Facilities.Inventory,
		venue.CoverImageId, venue.VideoId, venue.Dimensions.Length, venue.Dimensions.Width, venue.Dimensions.Height,
		venue.Surface, venue.Capacity, venue.IsIndoor, venue.Status, venue.CreatedAt,
	)
	if err != nil {
		if isUnique(err) {
			return domain.NewConflict("venue already exists")
		}
		return domain.NewInternal(err)
	}

	if len(venue.Images) > 0 {
		queryImage := `INSERT INTO venue_images (venue_id, file_id) VALUES ($1, $2)`
		for _, img := range venue.Images {
			if _, err := tx.ExecContext(ctx, queryImage, venue.ID, img.ID); err != nil {
				return domain.NewInternal(err)
			}
		}
	}

	return tx.Commit()
}

func (r *VenueRepo) ApproveVenue(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE venues SET status = 'active' WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *VenueRepo) RejectVenue(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE venues SET status = 'rejected' WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *VenueRepo) UpdateVenue(ctx context.Context, input VenueUpdateInput, id uuid.UUID) error {
	set := []string{}
	args := []interface{}{id}
	argIdx := 2
	if input.Name != nil {
		set = append(set, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *input.Name)
		argIdx++
	}

	if input.Description != nil {
		set = append(set, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *input.Description)
		argIdx++
	}

	if input.Address != nil {
		set = append(set, fmt.Sprintf("city = $%d", argIdx))
		args = append(args, &input.Address.City)
		argIdx++
		set = append(set, fmt.Sprintf("street = $%d", argIdx))
		args = append(args, &input.Address.Street)
		argIdx++
		set = append(set, fmt.Sprintf("house_number = $%d", argIdx))
		args = append(args, &input.Address.HouseNumber)
		argIdx++
		set = append(set, fmt.Sprintf("floor = $%d", argIdx))
		args = append(args, &input.Address.Floor)
		argIdx++
	}

	if input.Phone != nil {
		set = append(set, fmt.Sprintf("phone = $%d", argIdx))
		args = append(args, *input.Phone)
		argIdx++
	}
	if input.Sporttypes != nil {
		set = append(set, fmt.Sprintf("sport_types = $%d", argIdx))
		args = append(args, pq.Array(&input.Sporttypes))
		argIdx++
	}

	if input.Facilities != nil {
		set = append(set, fmt.Sprintf("cloakroom = $%d", argIdx))
		args = append(args, input.Facilities.CloakRoom)
		argIdx++
		set = append(set, fmt.Sprintf("stands = $%d", argIdx))
		args = append(args, input.Facilities.Stands)
		argIdx++
		set = append(set, fmt.Sprintf("shower = $%d", argIdx))
		args = append(args, input.Facilities.Shower)
		argIdx++
		set = append(set, fmt.Sprintf("lighting = $%d", argIdx))
		args = append(args, input.Facilities.Lighting)
		argIdx++
		set = append(set, fmt.Sprintf("parking = $%d", argIdx))
		args = append(args, input.Facilities.Parking)
		argIdx++
		set = append(set, fmt.Sprintf("inventory = $%d", argIdx))
		args = append(args, input.Facilities.Inventory)
		argIdx++
	}

	if input.CoverImageId != nil {
		set = append(set, fmt.Sprintf("cover_image_id = $%d", argIdx))
		args = append(args, *input.CoverImageId)
		argIdx++
	}

	if input.VideoId != nil {
		set = append(set, fmt.Sprintf("video_id = $%d", argIdx))
		args = append(args, *input.VideoId)
		argIdx++
	}

	if input.PricePerHalfHour != nil {
		set = append(set, fmt.Sprintf("price_per_half_hour = $%d", argIdx))
		args = append(args, *input.PricePerHalfHour)
		argIdx++
	}

	if input.Surface != nil {
		set = append(set, fmt.Sprintf("surface = $%d", argIdx))
		args = append(args, *input.Surface)
		argIdx++
	}

	if len(set) == 0 {
		return domain.NewValidation("no fields to update")
	}
	set = append(set, fmt.Sprintf("updated_at = $%d", argIdx))
	args = append(args, time.Now())

	query := fmt.Sprintf("UPDATE venues SET %s WHERE id=$1", strings.Join(set, ", "))
	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *VenueRepo) DeleteVenue(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM venues WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return domain.NewInternal(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.NewInternal(err)
	}
	if rowsAffected == 0 {
		return domain.NewNotFound("venue")
	}

	return nil
}

func (r *VenueRepo) UpdateStatusVenue(ctx context.Context, venueID uuid.UUID) error {
	query := `
		UPDATE venues 
		SET status = CASE 
			WHEN status = 'active' THEN 'inactive'::venue_status
			WHEN status = 'inactive' THEN 'active'::venue_status
		END,
		updated_at = NOW()
		WHERE id = $1 AND status IN ('active', 'inactive')`

	result, err := r.db.ExecContext(ctx, query, venueID)
	if err != nil {
		return domain.NewInternal(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.NewInternal(err)
	}
	if rowsAffected == 0 {
		return domain.NewConflict("venue not found or cannot toggle status in current state")
	}

	return nil
}

func (r *VenueRepo) UploadVenueImages(ctx context.Context, venueId uuid.UUID, fileIds []uuid.UUID) error {
	if len(fileIds) == 0 {
		return nil
	}

	query := `INSERT INTO venue_images (venue_id, file_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	for _, fileId := range fileIds {
		if _, err := r.db.ExecContext(ctx, query, venueId, fileId); err != nil {
			return domain.NewInternal(err)
		}
	}
	return nil
}

func (r *VenueRepo) DeleteVenueImages(ctx context.Context, venueId uuid.UUID, fileIds []uuid.UUID) error {
	query := `DELETE FROM venue_images WHERE venue_id = $1 AND file_id = ANY($2)`
	_, err := r.db.ExecContext(ctx, query, venueId, pq.Array(fileIds))
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *VenueRepo) CheckVenueDuplicate(ctx context.Context, params VenueDuplicateCheckParams) (*ResponseDetailsVenue, error) {
	query := `
		SELECT v.name, v.owner_id, av.city, av.street, av.house_number, v.status FROM venues v LEFT JOIN address_venue av ON v.address_id = av.id
		WHERE v.name = $1
		  AND v.owner_id = $2
		  AND av.city = $3
		  AND av.street = $4
		  AND av.house_number = $5`

	var venue ResponseDetailsVenue
	err := r.db.QueryRowContext(ctx, query, params.Name, params.OwnerId, params.City, params.Street, params.HouseNumber).Scan(
		&venue.Name,
		&venue.OwnerID,
		&venue.City,
		&venue.Street,
		&venue.HouseNumber,
		&venue.Status,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, domain.NewInternal(err)
	}
	return &venue, nil
}

func (r *VenueRepo) UpdateVenueRating(ctx context.Context, venue_id uuid.UUID, input VenueRatingInput) error {
	query := `UPDATE venues SET average_rating = $2, rating_infrastructure = $3, rating_staff = $4,
	rating_surface = $5, number_of_reviews = $6, updated_at = $7
	WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, venue_id, input.RatingAVG, input.RatingInfrastructureAVG, input.RatingStaffAVG,
		input.RatingSurfaceAVG, input.NumberOfReviews, time.Now())
	if err != nil {
		return domain.NewInternal(err)
	}

	return nil
}
