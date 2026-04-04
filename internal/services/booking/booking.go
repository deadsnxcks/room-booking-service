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
	bookingProvider BookingProvider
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

type BookingProvider interface {
	ListAllBookings(
		ctx context.Context, 
		limit, 
		offset int,
	) ([]models.Booking, int, error)

	ListBookingsByUserID(
		ctx context.Context,
		userID uuid.UUID,
	) ([]models.Booking, error)

	GetBookingByID(
		ctx context.Context, 
		id uuid.UUID,
	) (models.Booking, error)

	UpdateBookingStatus(
		ctx context.Context,
		id uuid.UUID,
		status string,
	) error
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
	bookingProvider BookingProvider,
	slotProvider SlotProvider,
	conferenceClient ConferenceProvider,
) *BookingService {
	return &BookingService{
		log: log,
		bookingSaver: bookingSaver,
		bookingProvider: bookingProvider,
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

func (b *BookingService) ListAllBookings(
	ctx context.Context, 
	page, pageSize int,
) ([]models.Booking, models.Pagination, error) {
    const op = "services.booking.ListAllBookings"

	log := b.log.With(slog.String("op", op))

    limit := pageSize
    offset := (page - 1) * pageSize

	log.Info("listing bookings")

    bookings, total, err := b.bookingProvider.ListAllBookings(ctx, limit, offset)
    if err != nil {
		log.Error("to list bookings failed", sl.Err(err))
        return []models.Booking{}, models.Pagination{}, fmt.Errorf("%s: %w", op, err)
    }

    pagination := models.Pagination{
        Page:     page,
        PageSize: pageSize,
        Total:    total,
    }

	log.Info("listing bookings successfully")

    return bookings, pagination, nil
}

func (b *BookingService) ListMyBookings(
	ctx context.Context, 
	userID uuid.UUID,
) ([]models.Booking, error) {
    const op = "services.booking.ListMyBookings"

    log := b.log.With(
        slog.String("op", op),
        slog.String("user_id", userID.String()),
    )

    bookings, err := b.bookingProvider.ListBookingsByUserID(ctx, userID)
    if err != nil {
        log.Error("failed to list user bookings", sl.Err(err))
        return nil, fmt.Errorf("%s: %w", op, err)
    }

    return bookings, nil
}

func (b *BookingService) CancelBooking(
	ctx context.Context, 
	bookingID uuid.UUID, 
	userID uuid.UUID,
) (models.Booking, error) {
    const op = "services.booking.CancelBooking"
    
    log := b.log.With(
        slog.String("op", op), 
        slog.String("booking_id", bookingID.String()),
    )

    booking, err := b.bookingProvider.GetBookingByID(ctx, bookingID)
    if err != nil {
        if errors.Is(err, repository.ErrBookingNotFound) {
            return models.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrBookingNotFound)
        }
        return models.Booking{}, fmt.Errorf("%s: %w", op, err)
    }

    if booking.UserID != userID {
        log.Warn(
			"attempt to cancel another user's booking", 
			slog.String("owner_id", booking.UserID.String()),
		)
		
        return models.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrAnotherUser)
    }

    if booking.Status == "cancelled" {
        log.Info("booking is already cancelled")
        return booking, nil
    }

    err = b.bookingProvider.UpdateBookingStatus(ctx, bookingID, "cancelled")
    if err != nil {
        log.Error("failed to update booking status", sl.Err(err))
        return models.Booking{}, fmt.Errorf("%s: %w", op, err)
    }

    log.Info("booking cancelled successfully")

    booking.Status = "cancelled"

    return booking, nil
}