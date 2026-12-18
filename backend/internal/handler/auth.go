package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/dto"
	"github.com/aurex/projectsphere/internal/ent"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/jwt"
	"github.com/aurex/projectsphere/pkg/response"
)

// Login authenticates any user (Super Admin or Tenant user) with the same endpoint.
// @Summary Login
// @Tags auth
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "credentials"
// @Success 200 {object} dto.LoginResponse
// @Failure 401 {object} map[string]any
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	u, err := h.R.FindUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		response.Unauthorized(c, "invalid credentials")
		return
	}
	if !u.IsActive {
		response.Forbidden(c, "account inactive")
		return
	}
	if !jwt.CheckPassword(u.PasswordHash, req.Password) {
		response.Unauthorized(c, "invalid credentials")
		return
	}
	tenantID := 0
	if u.TenantID != nil {
		tenantID = *u.TenantID
	}
	tok, err := jwt.Sign(u.ID, tenantID, string(u.Role), h.Cfg.JWTSecret)
	if err != nil {
		response.Internal(c, "token error")
		return
	}
	response.OK(c, dto.LoginResponse{
		Token: tok,
		User:  dto.UserOut{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: string(u.Role), TenantID: tenantID},
	})
}

// @Summary Current user
// @Tags auth
// @Security BearerAuth
// @Success 200 {object} dto.UserOut
// @Router /auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	uid := c.GetInt(middleware.CtxUserID)
	u, err := h.R.FindUserByID(c.Request.Context(), uid)
	if err != nil {
		response.NotFound(c, "user not found")
		return
	}
	tenantID := 0
	if u.TenantID != nil {
		tenantID = *u.TenantID
	}
	response.OK(c, dto.UserOut{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: string(u.Role), TenantID: tenantID})
}

// @Summary Health check
// @Tags system
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *Handler) Health(c *gin.Context) {
	response.OK(c, gin.H{"status": "ok"})
}

var _ = ent.IsNotFound
var _ = http.StatusOK
