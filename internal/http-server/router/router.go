package router

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/auth"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/booking"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/room"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/schedule"
	"github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/handlers/slot"
	mwAuth "github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/middleware/auth"
	mwLogger "github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/middleware/logger"
)

func New(
	log *slog.Logger,
	authHandler *auth.Handler,
	jwtVerifier mwAuth.TokenVerifier,
	roomHandler *room.Handler,
	scheduleHandler *schedule.Handler,
	slotHandler *slot.Handler,
	bookingHandler *booking.Handler,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	r.Use(gin.Recovery())

	r.Use(mwLogger.New(log))

	api := r.Group("/")
	{
		api.POST("/dummyLogin", authHandler.DummyLogin())

		api.POST("/register", authHandler.Register())

		api.POST("/login", authHandler.Login())

		api.GET("/_info", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "ok",
			})
		})

		protected := api.Group("/")
		protected.Use(mwAuth.CheckToken(jwtVerifier))
		{

			protected.GET("/rooms/list", roomHandler.ListRooms())
			protected.GET("/rooms/:roomId/slots/list", slotHandler.ListAvailableSlots())

			adminOnly := protected.Group("/")
			adminOnly.Use(mwAuth.RequireRole("admin"))
			{
				adminOnly.POST("/rooms/create", roomHandler.CreateRoom())
				adminOnly.POST("/rooms/:roomId/schedule/create", scheduleHandler.CreateSchedule())
				adminOnly.GET("/bookings/list", bookingHandler.ListAllBookings())
			}

			userOnly := protected.Group("/")
			userOnly.Use(mwAuth.RequireRole("user"))
			{
				userOnly.POST("/bookings/create", bookingHandler.CreateBooking())
				userOnly.GET("/bookings/my", bookingHandler.ListMyBookings())
				userOnly.POST("/bookings/:bookingId/cancel", bookingHandler.CancelBooking())
			}
		}

	}

	return r
}
