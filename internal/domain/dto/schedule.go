package dto

type CreateScheduleRequest struct {
	DaysOfWeek 	[]int   	`json:"daysOfWeek" binding:"required,dive,oneof=1 2 3 4 5 6 7"`
	StartTime   string  	`json:"startTime" binding:"required,datetime=15:04"`
	EndTime     string  	`json:"endTime" binding:"required,datetime=15:04"`
}