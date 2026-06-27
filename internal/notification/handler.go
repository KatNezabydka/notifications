package notification

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"notifications-api/internal/auth"
	"notifications-api/internal/httpx"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

// service is the business behaviour the handler depends on. Every operation is
// scoped to the authenticated user.
type service interface {
	Create(ctx context.Context, userID int64, in CreateInput) (*Notification, error)
	Get(ctx context.Context, userID, id int64) (*Notification, error)
	List(ctx context.Context, userID int64, limit, offset int) ([]Notification, error)
	Update(ctx context.Context, userID, id int64, in UpdateInput) (*Notification, error)
	Delete(ctx context.Context, userID, id int64) error
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

// Register wires the CRUD routes onto the given router.
func (h *Handler) Register(r gin.IRouter) {
	r.POST("/notifications", h.create)
	r.GET("/notifications", h.list)
	r.GET("/notifications/:id", h.get)
	r.PUT("/notifications/:id", h.update)
	r.DELETE("/notifications/:id", h.delete)
}

func (h *Handler) create(c *gin.Context) {
	var in CreateInput
	if err := bind(c, &in); err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := in.validate(); err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	n, err := h.svc.Create(c.Request.Context(), auth.UserID(c), in)
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "could not create notification")
		return
	}
	httpx.OK(c, http.StatusCreated, gin.H{"notification": n})
}

func (h *Handler) list(c *gin.Context) {
	limit, offset := pagination(c)
	notifications, err := h.svc.List(c.Request.Context(), auth.UserID(c), limit, offset)
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "could not list notifications")
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{
		"notifications": notifications,
		"pagination":    httpx.Pagination{Limit: limit, Offset: offset},
	})
}

func (h *Handler) get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	n, err := h.svc.Get(c.Request.Context(), auth.UserID(c), id)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "notification not found")
		return
	}
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "could not get notification")
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"notification": n})
}

func (h *Handler) update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var in UpdateInput
	if err := bind(c, &in); err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := in.validate(); err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	n, err := h.svc.Update(c.Request.Context(), auth.UserID(c), id, in)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "notification not found")
		return
	}
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "could not update notification")
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"notification": n})
}

func (h *Handler) delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	err = h.svc.Delete(c.Request.Context(), auth.UserID(c), id)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "notification not found")
		return
	}
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "could not delete notification")
		return
	}
	httpx.OK(c, http.StatusOK, nil)
}

// pagination reads limit/offset query params, applying sane defaults and a cap.
func pagination(c *gin.Context) (limit, offset int) {
	limit, offset = defaultLimit, 0
	if v, err := strconv.Atoi(c.Query("limit")); err == nil && v > 0 {
		limit = v
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if v, err := strconv.Atoi(c.Query("offset")); err == nil && v > 0 {
		offset = v
	}
	return limit, offset
}

func parseID(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}

func bind(c *gin.Context, dst any) error {
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid request body")
	}
	return nil
}
