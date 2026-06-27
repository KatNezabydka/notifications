package user

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"notifications-api/internal/httpx"
)

// service is the business behaviour the handler depends on.
type service interface {
	SignUp(ctx context.Context, creds Credentials) (*User, string, error)
	LogIn(ctx context.Context, creds Credentials) (*User, string, error)
}

// authData is the success payload returned by signup and login.
type authData struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

// Register wires the public auth routes onto the given router.
func (h *Handler) Register(r gin.IRouter) {
	r.POST("/signup", h.signup)
	r.POST("/login", h.login)
}

func (h *Handler) signup(c *gin.Context) {
	var in Credentials
	if err := bind(c, &in); err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := in.validate(); err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	u, token, err := h.svc.SignUp(c.Request.Context(), in)
	if errors.Is(err, ErrUsernameTaken) {
		httpx.Error(c, http.StatusConflict, "username already taken")
		return
	}
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "could not create user")
		return
	}
	httpx.OK(c, http.StatusCreated, authData{Token: token, User: u})
}

func (h *Handler) login(c *gin.Context) {
	var in Credentials
	if err := bind(c, &in); err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	u, token, err := h.svc.LogIn(c.Request.Context(), in)
	if errors.Is(err, ErrInvalidCredentials) {
		httpx.Error(c, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, "could not log in")
		return
	}
	httpx.OK(c, http.StatusOK, authData{Token: token, User: u})
}

func bind(c *gin.Context, dst any) error {
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid request body")
	}
	return nil
}
