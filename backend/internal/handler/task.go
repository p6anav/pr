package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/dto"
	"github.com/aurex/projectsphere/internal/ent/task"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary List tasks
// @Tags tasks
// @Security BearerAuth
// @Router /tasks [get]
func (h *Handler) ListTasks(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	page, size := pageParams(c)
	projectID, _ := strconv.Atoi(c.Query("project_id"))
	assigneeID, _ := strconv.Atoi(c.Query("assignee_id"))
	items, total, err := h.R.ListTasks(c.Request.Context(), tid, page, size, c.Query("q"), c.Query("status"), c.Query("sort"), projectID, assigneeID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"items": items, "total": total, "page": page, "page_size": size})
}

// @Summary Create task (transaction: task + notification + audit)
// @Tags tasks
// @Security BearerAuth
// @Router /tasks [post]
func (h *Handler) CreateTask(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	uid := c.GetInt(middleware.CtxUserID)
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	t, err := h.S.CreateTask(c.Request.Context(), tid, uid, req.ProjectID, req.Title, req.Description, req.Status, req.Priority, req.DueDate, req.AssigneeID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, t)
}

// @Summary Get task
// @Tags tasks
// @Security BearerAuth
// @Router /tasks/{id} [get]
func (h *Handler) GetTask(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	t, err := h.R.C.Task.Query().Where(task.IDEQ(id), task.TenantIDEQ(tid)).Only(c.Request.Context())
	if err != nil {
		response.NotFound(c, "task not found")
		return
	}
	response.OK(c, t)
}

// @Summary Update task
// @Tags tasks
// @Security BearerAuth
// @Router /tasks/{id} [patch]
func (h *Handler) UpdateTask(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	upd := h.R.C.Task.UpdateOneID(id).Where(task.TenantIDEQ(tid))
	if req.Title != nil {
		upd.SetTitle(*req.Title)
	}
	if req.Description != nil {
		upd.SetDescription(*req.Description)
	}
	if req.Status != nil {
		upd.SetStatus(task.Status(*req.Status))
	}
	if req.Priority != nil {
		upd.SetPriority(task.Priority(*req.Priority))
	}
	if req.AssigneeID != nil {
		upd.SetAssigneeID(*req.AssigneeID)
	}
	t, err := upd.Save(c.Request.Context())
	if err != nil {
		response.NotFound(c, "task not found")
		return
	}
	response.OK(c, t)
}

// @Summary Delete task
// @Tags tasks
// @Security BearerAuth
// @Router /tasks/{id} [delete]
func (h *Handler) DeleteTask(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	n, err := h.R.C.Task.Delete().Where(task.IDEQ(id), task.TenantIDEQ(tid)).Exec(c.Request.Context())
	if err != nil || n == 0 {
		response.NotFound(c, "task not found")
		return
	}
	c.Status(204)
}
