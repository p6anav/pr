package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/dto"
	"github.com/aurex/projectsphere/internal/ent/project"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary List projects
// @Tags projects
// @Security BearerAuth
// @Router /projects [get]
func (h *Handler) ListProjects(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	page, size := pageParams(c)
	items, total, err := h.R.ListProjects(c.Request.Context(), tid, page, size, c.Query("q"), c.Query("status"), c.Query("sort"))
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"items": items, "total": total, "page": page, "page_size": size})
}

// @Summary Create project
// @Tags projects
// @Security BearerAuth
// @Router /projects [post]
func (h *Handler) CreateProject(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	var req dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	p, err := h.S.CreateProject(c.Request.Context(), tid, req.Name, req.Description, req.Status, req.Priority, req.ManagerID, req.StartDate, req.EndDate)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, p)
}

// @Summary Get project
// @Tags projects
// @Security BearerAuth
// @Router /projects/{id} [get]
func (h *Handler) GetProject(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	p, err := h.R.C.Project.Query().Where(project.IDEQ(id), project.TenantIDEQ(tid)).Only(c.Request.Context())
	if err != nil {
		response.NotFound(c, "project not found")
		return
	}
	response.OK(c, p)
}

// @Summary Update project
// @Tags projects
// @Security BearerAuth
// @Router /projects/{id} [patch]
func (h *Handler) UpdateProject(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	upd := h.R.C.Project.UpdateOneID(id).Where(project.TenantIDEQ(tid))
	if req.Name != nil {
		upd.SetName(*req.Name)
	}
	if req.Description != nil {
		upd.SetDescription(*req.Description)
	}
	if req.Status != nil {
		upd.SetStatus(project.Status(*req.Status))
	}
	if req.Priority != nil {
		upd.SetPriority(project.Priority(*req.Priority))
	}
	if req.ManagerID != nil {
		upd.SetManagerID(*req.ManagerID)
	}
	p, err := upd.Save(c.Request.Context())
	if err != nil {
		response.NotFound(c, "project not found")
		return
	}
	response.OK(c, p)
}

// @Summary Delete project
// @Tags projects
// @Security BearerAuth
// @Router /projects/{id} [delete]
func (h *Handler) DeleteProject(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	n, err := h.R.C.Project.Delete().Where(project.IDEQ(id), project.TenantIDEQ(tid)).Exec(c.Request.Context())
	if err != nil || n == 0 {
		response.NotFound(c, "project not found")
		return
	}
	c.Status(204)
}

// @Summary Add project members
// @Tags projects
// @Security BearerAuth
// @Router /projects/{id}/members [post]
func (h *Handler) AddProjectMembers(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	if _, err := h.R.C.Project.Query().Where(project.IDEQ(id), project.TenantIDEQ(tid)).Only(c.Request.Context()); err != nil {
		response.NotFound(c, "project not found")
		return
	}
	var req dto.AddMembersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	for _, uid := range req.UserIDs {
		_, _ = h.R.C.ProjectMember.Create().SetTenantID(tid).SetProjectID(id).SetUserID(uid).Save(c.Request.Context())
	}
	response.OK(c, gin.H{"ok": true})
}

// @Summary List project members
// @Tags projects
// @Security BearerAuth
// @Router /projects/{id}/members [get]
func (h *Handler) ListProjectMembers(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	items, _ := h.R.ListProjectMembers(c.Request.Context(), tid, id)
	response.OK(c, gin.H{"items": items})
}
