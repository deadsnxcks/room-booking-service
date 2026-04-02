package response

import "github.com/gin-gonic/gin"

const (
    CodeInvalidRequest     = "INVALID_REQUEST"
    CodeUnauthorized       = "UNAUTHORIZED"
    CodeNotFound           = "NOT_FOUND"
    CodeRoomNotFound       = "ROOM_NOT_FOUND"
    CodeSlotNotFound       = "SLOT_NOT_FOUND"
    CodeSlotAlreadyBooked  = "SLOT_ALREADY_BOOKED"
    CodeBookingNotFound    = "BOOKING_NOT_FOUND"
    CodeForbidden          = "FORBIDDEN"
    CodeScheduleExists     = "SCHEDULE_EXISTS"
    CodeInternalError      = "INTERNAL_ERROR"
)

func Error(c *gin.Context, statusCode int, code string, message string) {
    c.JSON(statusCode, gin.H{
        "error": gin.H{
            "code":    code,
            "message": message,
        },
    })
}