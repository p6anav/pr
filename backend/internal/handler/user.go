package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/dto"
	"github.com/aurex/projectsphere/internal/ent/user"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/jwt"
	"github.com/aurex/projectsphere/pkg/response"
)

func pageParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return page, size
}

// @Summary List users in current tenant
// @Tags users
// @Security BearerAuth
// @Router /users [get]
func (h *Handler) ListUsers(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	page, size := pageParams(c)
	items, total, err := h.R.ListUsers(c.Request.Context(), tid, page, size, c.Query("q"), c.Query("role"))
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	out := make([]dto.UserOut, 0, len(items))
	for _, u := range items {
		tn := 0
		if u.TenantID != nil {
			tn = *u.TenantID
		}
		out = append(out, dto.UserOut{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: string(u.Role), TenantID: tn})
	}
	response.OK(c, gin.H{"items": out, "total": total, "page": page, "page_size": size})
}

// @Summary Create user in current tenant
// @Tags users
// @Security BearerAuth
// @Router /users [post]
func (h *Handler) CreateUser(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	hash, _ := jwt.HashPassword(req.Password)
	u, err := h.R.C.User.Create().SetTenantID(tid).SetEmail(req.Email).SetPasswordHash(hash).
		SetFullName(req.FullName).SetRole(user.Role(req.Role)).Save(c.Request.Context())
	if err != nil {
		response.Conflict(c, err.Error())
		return
	}
	response.Created(c, dto.UserOut{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: string(u.Role), TenantID: tid})
}

// @Summary Update user
// @Tags users
// @Security BearerAuth
// @Router /users/{id} [patch]
func (h *Handler) UpdateUser(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	upd := h.R.C.User.UpdateOneID(id).Where(user.TenantIDEQ(tid))
	if req.FullName != nil {
		upd.SetFullName(*req.FullName)
	}
	if req.Role != nil {
		upd.SetRole(user.Role(*req.Role))
	}
	if req.IsActive != nil {
		upd.SetIsActive(*req.IsActive)
	}
	u, err := upd.Save(c.Request.Context())
	if err != nil {
		response.NotFound(c, "user not found")
		return
	}
	response.OK(c, dto.UserOut{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: string(u.Role), TenantID: tid})
}

// @Summary Get current organization profile
// @Tags organization
// @Security BearerAuth
// @Router /org [get]
func (h *Handler) GetOrg(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	t, err := h.R.C.Tenant.Get(c.Request.Context(), tid)
	if err != nil {
		response.NotFound(c, "org not found")
		return
	}
	response.OK(c, t)
}

// @Summary Update organization profile
// @Tags organization
// @Security BearerAuth
// @Router /org [patch]
func (h *Handler) UpdateOrg(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	var req dto.UpdateOrgRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	upd := h.R.C.Tenant.UpdateOneID(tid)
	if req.Name != nil {
		upd.SetName(*req.Name)
	}
	if req.ContactEmail != nil {
		upd.SetContactEmail(*req.ContactEmail)
	}
	t, err := upd.Save(c.Request.Context())
	if err != nil {
		response.NotFound(c, "org not found")
		return
	}
	response.OK(c, t)
}
