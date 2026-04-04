package servicebooking

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/domain/models"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/lib/logger/sl"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/repository"
)

type BookingService struct {
	log *slog.Logger
	bookingSaver BookingSaver
	slotProvider SlotProvider
	conferenceClient ConferenceProvider
}

type BookingSaver interface {
	SaveBooking(
		ctx context.Context,
		id uuid.UUID,
		slotID uuid.UUID,
		userID uuid.UUID,
		confLink string,
	) (models.Booking, error)
}

type SlotProvider interface {
	GetSlotByID(
		ctx context.Context, 
		id uuid.UUID,
	) (models.Slot, error)
}

type ConferenceProvider interface {
    GenerateLink(ctx context.Context) (string, error)
}

func New(
	log *slog.Logger,
	bookingSaver BookingSaver,
	slotProvider SlotProvider,
	conferenceClient ConferenceProvider,
) *BookingService {
	return &BookingService{
		log: log,
		bookingSaver: bookingSaver,
		slotProvider: slotProvider,
		conferenceClient: conferenceClient,
	}
}

func (b *BookingService) CreateBooking(
	ctx context.Context,
	slotID uuid.UUID,
	userID uuid.UUID,
	createConfLink bool,
) (models.Booking, error) {
	const op = "services.booking.CreateBooking"

	log := b.log.With(
		slog.String("op", op),
		slog.String("user_id", userID.String()),
		slog.String("slot_id", slotID.String()),
	)

	log.Info("creating booking")

	slot, err := b.slotProvider.GetSlotByID(ctx, slotID)
    if err != nil {
        if errors.Is(err, repository.ErrSlotNotFound) {
			log.Warn("slot not found")
            return models.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrSlotNotFound)
        }
        return models.Booking{}, fmt.Errorf("%s: %w", op, err)
    }

    if slot.Start.Before(time.Now().UTC()) {
		log.Warn("slot in the past")
        return models.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrSlotInPast)
    }

	var confLink string

    if createConfLink {
        link, err := b.conferenceClient.GenerateLink(ctx)
        if err != nil {
            log.Error("failed to generate conference link", sl.Err(err))
            return models.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrConferenceServiceUnavailable)
        }

		log.Info(
			"conference link generated successfully", 
			slog.String("conf_link", link),
		)
        confLink = link
    }

	booking, err := b.bookingSaver.SaveBooking(
		ctx,
		uuid.New(),
		slotID,
		userID,
		confLink,
	)

	if err != nil {
		if errors.Is(err, repository.ErrSlotAlreadyBooked) {
			log.Warn("slot is already booked")
			return models.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrSlotAlreadyBooked)
		}

		if errors.Is(err, repository.ErrInvalidSlotOrUser) {
			log.Warn("slot or user does not exist")
			return models.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrInvalidSlotOrUser)
		}

		log.Error("failed to create booking", sl.Err(err))
		return models.Booking{}, fmt.Errorf("%s: %w", op, err)
	}


	log.Info("booking saved successfully")

	return booking, nil
}