package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/model"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/service"
)

// ค่าเริ่มต้นของ pagination เมื่อ client ไม่ได้ส่ง ?page= หรือ ?page_size= มา
const (
	defaultPage     = 1
	defaultPageSize = 10
)

// ParcelHandler รับ HTTP request เรื่องพัสดุ แล้วส่งต่อให้ service
type ParcelHandler struct {
	service *service.ParcelService
}

func NewParcelHandler(parcelService *service.ParcelService) *ParcelHandler {
	return &ParcelHandler{service: parcelService}
}

// RegisterRoutes ผูก URL เข้ากับ function (รวมไว้ที่เดียว ดูง่ายว่ามี endpoint อะไรบ้าง)
func (h *ParcelHandler) RegisterRoutes(e *echo.Echo) {
	e.POST("/parcels", h.Create)
	e.GET("/parcels", h.List)
	e.GET("/parcels/:id", h.GetByID)
	e.PATCH("/parcels/:id/status", h.UpdateStatus)
}

// ErrorResponse คือรูปแบบ JSON เวลามี error ทุก endpoint ใช้แบบเดียวกัน
// frontend จะได้อ่าน field "error" ไปแสดงได้เลย
type ErrorResponse struct {
	Error string `json:"error" example:"validation failed: sender_name must not be empty"`
}

// UpdateStatusRequest คือ body ของ PATCH /parcels/:id/status
type UpdateStatusRequest struct {
	Status string `json:"status" example:"PACKED"`
}

// Create godoc
//
//	@Summary		Create a parcel
//	@Description	Creates a new parcel. Status always starts as PENDING. All fields are required (not empty).
//	@Tags			parcels
//	@Accept			json
//	@Produce		json
//	@Param			parcel	body		service.CreateParcelInput	true	"Parcel data"
//	@Success		201		{object}	model.Parcel
//	@Failure		400		{object}	ErrorResponse	"Empty field or invalid JSON"
//	@Failure		409		{object}	ErrorResponse	"tracking_number already exists"
//	@Failure		500		{object}	ErrorResponse
//	@Router			/parcels [post]
func (h *ParcelHandler) Create(c echo.Context) error {
	var input service.CreateParcelInput
	// Bind แปลง JSON body เป็น struct ถ้า JSON ผิดรูปแบบจะได้ error
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid JSON body"})
	}

	parcel, err := h.service.Create(c.Request().Context(), input)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusCreated, parcel)
}

// List godoc
//
//	@Summary		List parcels
//	@Description	Returns parcels page by page, newest first. Optionally filter by status.
//	@Tags			parcels
//	@Produce		json
//	@Param			page		query		int		false	"Page number (starts at 1)"	default(1)
//	@Param			page_size	query		int		false	"Items per page (1-100)"		default(10)
//	@Param			status		query		string	false	"Filter by status"				Enums(PENDING, PACKED, SHIPPED, DELIVERED, CANCELLED)
//	@Success		200			{object}	service.ListResult
//	@Failure		400			{object}	ErrorResponse
//	@Failure		500			{object}	ErrorResponse
//	@Router			/parcels [get]
func (h *ParcelHandler) List(c echo.Context) error {
	page, err := queryInt(c, "page", defaultPage)
	if err != nil {
		return respondError(c, err)
	}
	pageSize, err := queryInt(c, "page_size", defaultPageSize)
	if err != nil {
		return respondError(c, err)
	}

	// status ว่าง = ไม่ filter, ถ้าส่งมาต้องเป็นสถานะที่มีจริง
	var status model.Status
	if raw := c.QueryParam("status"); raw != "" {
		status, err = service.ParseStatus(raw)
		if err != nil {
			return respondError(c, err)
		}
	}

	result, err := h.service.List(c.Request().Context(), status, page, pageSize)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}

// GetByID godoc
//
//	@Summary		Get a parcel by ID
//	@Description	Returns one parcel. Cached in Redis; the cache is cleared when the status changes.
//	@Tags			parcels
//	@Produce		json
//	@Param			id	path		int	true	"Parcel ID"
//	@Success		200	{object}	model.Parcel
//	@Failure		400	{object}	ErrorResponse	"ID is not a number"
//	@Failure		404	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/parcels/{id} [get]
func (h *ParcelHandler) GetByID(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return respondError(c, err)
	}

	parcel, err := h.service.GetByID(c.Request().Context(), id)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, parcel)
}

// UpdateStatus godoc
//
//	@Summary		Update parcel status
//	@Description	Allowed: PENDING→PACKED→SHIPPED→DELIVERED (no skipping, no going back).
//	@Description	CANCELLED only from PENDING or PACKED. DELIVERED and CANCELLED are final.
//	@Tags			parcels
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int					true	"Parcel ID"
//	@Param			body	body		UpdateStatusRequest	true	"New status"
//	@Success		200		{object}	model.Parcel
//	@Failure		400		{object}	ErrorResponse	"Unknown status or transition not allowed"
//	@Failure		404		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse	"Status was changed by another request at the same time"
//	@Failure		500		{object}	ErrorResponse
//	@Router			/parcels/{id}/status [patch]
func (h *ParcelHandler) UpdateStatus(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return respondError(c, err)
	}

	var req UpdateStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid JSON body"})
	}

	newStatus, err := service.ParseStatus(req.Status)
	if err != nil {
		return respondError(c, err)
	}

	parcel, err := h.service.UpdateStatus(c.Request().Context(), id, newStatus)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, parcel)
}

// respondError แปลง error ของแอปเป็น HTTP status code ที่เหมาะสม
// รวมไว้ที่เดียว (DRY) ทุก endpoint จะตอบ error รูปแบบเดียวกัน
func respondError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, model.ErrValidation), errors.Is(err, model.ErrInvalidStatusTransition):
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	case errors.Is(err, model.ErrNotFound):
		return c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case errors.Is(err, model.ErrDuplicateTrackingNumber), errors.Is(err, model.ErrStatusChangedConcurrently):
		return c.JSON(http.StatusConflict, ErrorResponse{Error: err.Error()})
	default:
		// error ที่ไม่ได้คาดไว้ (เช่น DB ล่ม): log รายละเอียดไว้ดูเอง
		// แต่ตอบ client แค่ข้อความกลางๆ เพื่อไม่ให้หลุดข้อมูลภายใน (เช่นชื่อตาราง, SQL)
		log.Printf("internal error: %v", err)
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
	}
}

// pathID อ่าน :id จาก URL แล้วแปลงเป็นตัวเลข
func pathID(c echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%w: id must be a positive number", model.ErrValidation)
	}
	return id, nil
}

// queryInt อ่าน query param ที่เป็นตัวเลข ถ้าไม่ได้ส่งมาใช้ค่า defaultValue
func queryInt(c echo.Context, name string, defaultValue int) (int, error) {
	raw := c.QueryParam(name)
	if raw == "" {
		return defaultValue, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%w: %s must be a number", model.ErrValidation, name)
	}
	return value, nil
}
