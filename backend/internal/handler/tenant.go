package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/dto"
	"github.com/aurex/projectsphere/internal/ent"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary List tenants
// @Tags admin
// @Security BearerAuth
// @Success 200 {array} ent.Tenant
// @Router /admin/tenants [get]
func (h *Handler) ListTenants(c *gin.Context) {
	page, size := pageParams(c)
	items, total, err := h.R.ListTenants(c.Request.Context(), page, size, c.Query("q"), c.Query("status"))
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"items": items, "total": total, "page": page, "page_size": size})
}

// @Summary Create tenant (with initial org admin) in a transaction
// @Tags admin
// @Security BearerAuth
// @Router /admin/tenants [post]
func (h *Handler) CreateTenant(c *gin.Context) {
	var req dto.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	t, admin, err := h.S.CreateTenantWithAdmin(c.Request.Context(), req.Name, req.Slug, req.ContactEmail, req.AdminEmail, req.AdminName, req.AdminPassword)
	if err != nil {
		response.Conflict(c, err.Error())
		return
	}
	response.Created(c, gin.H{"tenant": t, "admin": dto.UserOut{ID: admin.ID, Email: admin.Email, FullName: admin.FullName, Role: string(admin.Role), TenantID: t.ID}})
}

// @Summary Activate/deactivate tenant
// @Tags admin
// @Security BearerAuth
// @Router /admin/tenants/{id}/status [patch]
func (h *Handler) UpdateTenantStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateTenantStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	t, err := h.S.UpdateTenantStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		response.NotFound(c, "tenant not found")
		return
	}
	response.OK(c, t)
}

// @Summary Admin dashboard
// @Tags admin
// @Security BearerAuth
// @Router /admin/dashboard [get]
func (h *Handler) AdminDashboard(c *gin.Context) {
	ctx := c.Request.Context()
	total, _ := h.R.C.Tenant.Query().Count(ctx)
	active, _ := h.R.C.Tenant.Query().Where().Count(ctx)
	_ = active
	users, _ := h.R.C.User.Query().Count(ctx)
	response.OK(c, gin.H{"tenants_total": total, "users_total": users})
}

var _ = middleware.CtxUserID
var _ = ent.IsNotFound
