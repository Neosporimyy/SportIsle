package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/maps"
	"context"
	"fmt"
	"mime/multipart"
	"time"

	"github.com/google/uuid"
)

type VenueService struct {
	repo        repository.Venues
	fileService Files
	maps        maps.Provider
}

func NewVenueService(repo repository.Venues, fileService Files, maps maps.Provider) *VenueService {
	return &VenueService{
		repo:        repo,
		maps:        maps,
		fileService: fileService,
	}
}

func (s *VenueService) GetVenuesWithFilters(ctx context.Context, filters repository.VenueFilters) ([]repository.ResponseVenue, int, error) {
	venues, total, err := s.repo.GetVenuesWithFilters(ctx, filters)
	if err != nil {
		return nil, 0, domain.PassThrough(err)
	}
	return venues, total, nil
}

func (s *VenueService) GetAllDetailsVenue(ctx context.Context, id_venue uuid.UUID) (*repository.ResponseDetailsVenue, error) {
	venue, err := s.repo.GetAllDetailsVenue(ctx, id_venue)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	return venue, nil
}

func (s *VenueService) GetCitiesOfActiveVenues(ctx context.Context) ([]repository.CityItem, error) {
	cities, err := s.repo.GetCitiesOfActiveVenues(ctx)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	return cities, nil
}

func (s *VenueService) GetMyVenues(ctx context.Context, owner_id uuid.UUID) ([]repository.ReponseMyVenue, error) {
	venues, err := s.repo.GetMyVenues(ctx, owner_id)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	return venues, nil
}

func (s *VenueService) CreateVenue(ctx context.Context, input VenueInput) error {
	fullAddress := fmt.Sprintf("%s, %s, %s", input.City, input.Street, input.HouseNumber)

	geoObj, err := s.maps.Geocode(ctx, fullAddress)
	if err != nil {
		return domain.NewValidation("invalid address: check city, street, and house number")
	}

	cityGeo, err := s.maps.GeocodeCity(ctx, input.City)
	if err != nil {
		cityGeo = geoObj
	}

	existingVenue, err := s.repo.CheckVenueDuplicate(ctx, repository.VenueDuplicateCheckParams{
		Name:        input.Name,
		City:        geoObj.Address.City,
		Street:      geoObj.Address.Street,
		HouseNumber: geoObj.Address.HouseNumber,
		OwnerId:     input.OwnerId,
	})
	if err != nil {
		return domain.NewInternal(err)
	}
	if existingVenue != nil {
		return domain.NewConflict("venue with this name and address already exists")
	}

	venue := repository.VenueInput{
		ID:            input.Id,
		Name:          input.Name,
		OwnerID:       input.OwnerId,
		Description:   input.Description,
		AddressId:     uuid.New(),
		City:          geoObj.Address.City,
		Street:        geoObj.Address.Street,
		HouseNumber:   geoObj.Address.HouseNumber,
		Floor:         input.Floor,
		Latitude:      geoObj.Latitude,
		Longitude:     geoObj.Longitude,
		CityLatitude:  cityGeo.Latitude,
		CityLongitude: cityGeo.Longitude,
		Phone:         input.Phone,
		SportTypes:    input.SportTypes,
		Facilities: domain.Facilities{
			CloakRoom: input.Facilities.CloakRoom,
			Stands:    input.Facilities.Stands,
			Shower:    input.Facilities.Shower,
			Lighting:  input.Facilities.Lighting,
			Parking:   input.Facilities.Parking,
			Inventory: input.Facilities.Inventory,
		},
		CoverImage:   input.CoverImage,
		CoverImageId: input.CoverImage.ID,
		Images:       input.Images,
		Dimensions: domain.Dimensions{
			Length: input.Dimensions.Length,
			Width:  input.Dimensions.Width,
			Height: input.Dimensions.Height,
		},
		Surface:   input.Surface,
		Capacity:  input.Capacity,
		IsIndoor:  input.IsIndoor,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
	}
	if input.Video != nil {
		venue.Video = input.Video
		venue.VideoId = &input.Video.ID
	}

	if err := s.repo.CreateVenue(ctx, venue); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func (s *VenueService) UpdateVenue(ctx context.Context, input repository.VenueUpdateInput, id uuid.UUID) error {
	if err := s.repo.UpdateVenue(ctx, input, id); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func (s *VenueService) DeleteVenue(ctx context.Context, id uuid.UUID) error {
	venue, err := s.repo.GetAllDetailsVenue(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}

	_ = s.fileService.DeleteFile(ctx, venue.CoverImageId)
	if venue.VideoId != nil {
		_ = s.fileService.DeleteFile(ctx, *venue.VideoId)
	}
	for _, img := range venue.Images {
		_ = s.fileService.DeleteFile(ctx, img.ID)
	}

	if err := s.repo.DeleteVenue(ctx, id); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func (s *VenueService) UpdateStatusVenue(ctx context.Context, venueId uuid.UUID) error {
	if err := s.repo.UpdateStatusVenue(ctx, venueId); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func (s *VenueService) UploadVenueImages(ctx context.Context, venueId uuid.UUID, ownerId uuid.UUID, fileHeaders []*multipart.FileHeader) error {
	if len(fileHeaders) == 0 {
		return domain.NewValidation("no images provided")
	}

	uploaded, err := s.fileService.UploadPhotos(ctx, fileHeaders, ownerId)
	if err != nil {
		return domain.PassThrough(err)
	}

	fileIDs := make([]uuid.UUID, len(uploaded))
	for i, f := range uploaded {
		fileIDs[i] = f.ID
	}

	if err := s.repo.UploadVenueImages(ctx, venueId, fileIDs); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}


func (s *VenueService) DeleteVenueImages(ctx context.Context, venueId uuid.UUID, fileIds []uuid.UUID) error {
	if len(fileIds) == 0 {
		return domain.NewValidation("no file ids provided")
	}
	if err := s.repo.DeleteVenueImages(ctx, venueId, fileIds); err != nil {
		return domain.PassThrough(err)
	}
	for _, id := range fileIds {
		_ = s.fileService.DeleteFile(ctx, id)
	}
	return nil
}
