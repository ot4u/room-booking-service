package handler

import (
	contract "github.com/avito-internships/test-backend-1-ot4u/api"
)

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type TokenResponse = contract.Token

type UserResponse struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Role      string  `json:"role"`
	CreatedAt *string `json:"createdAt"`
}

type RoomResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
	CreatedAt   *string `json:"createdAt"`
}

type ScheduleResponse struct {
	ID         string `json:"id,omitempty"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type SlotResponse struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type BookingResponse struct {
	ID             string  `json:"id"`
	SlotID         string  `json:"slotId"`
	UserID         string  `json:"userId"`
	Status         string  `json:"status"`
	ConferenceLink *string `json:"conferenceLink"`
	CreatedAt      *string `json:"createdAt"`
}

type PaginationResponse struct {
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
	Total    int64 `json:"total"`
}

type UserEnvelope struct {
	User UserResponse `json:"user"`
}

type RoomEnvelope struct {
	Room RoomResponse `json:"room"`
}

type RoomsEnvelope struct {
	Rooms []RoomResponse `json:"rooms"`
}

type ScheduleEnvelope struct {
	Schedule ScheduleResponse `json:"schedule"`
}

type SlotsEnvelope struct {
	Slots []SlotResponse `json:"slots"`
}

type BookingEnvelope struct {
	Booking BookingResponse `json:"booking"`
}

type BookingsEnvelope struct {
	Bookings []BookingResponse `json:"bookings"`
}

type BookingsListEnvelope struct {
	Bookings   []BookingResponse  `json:"bookings"`
	Pagination PaginationResponse `json:"pagination"`
}

type RegisterJSONRequestBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginJSONRequestBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type DummyLoginJSONRequestBody struct {
	Role string `json:"role"`
}

type RoomsCreateJSONRequestBody struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type RoomsRoomIDScheduleCreateJSONRequestBody struct {
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type BookingsCreateJSONRequestBody struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink *bool  `json:"createConferenceLink"`
}

type GetBookingsListParams = contract.GetBookingsListParams

type GetRoomsRoomIdSlotsListParams = contract.GetRoomsRoomIdSlotsListParams
