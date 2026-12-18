package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/dto"
	"github.com/aurex/projectsphere/internal/ent/task"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary List task comments
// @Tags comments
// @Security BearerAuth
// @Router /tasks/{id}/comments [get]
func (h *Handler) ListComments(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	taskID, _ := strconv.Atoi(c.Param("id"))
	if _, err := h.R.C.Task.Query().Where(task.IDEQ(taskID), task.TenantIDEQ(tid)).Only(c.Request.Context()); err != nil {
		response.NotFound(c, "task not found")
		return
	}
	items, err := h.R.ListComments(c.Request.Context(), tid, taskID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"items": items})
}

// @Summary Add task comment
// @Tags comments
// @Security BearerAuth
// @Router /tasks/{id}/comments [post]
func (h *Handler) CreateComment(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	uid := c.GetInt(middleware.CtxUserID)
	taskID, _ := strconv.Atoi(c.Param("id"))
	if _, err := h.R.C.Task.Query().Where(task.IDEQ(taskID), task.TenantIDEQ(tid)).Only(c.Request.Context()); err != nil {
		response.NotFound(c, "task not found")
		return
	}
	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cm, err := h.R.C.Comment.Create().SetTenantID(tid).SetTaskID(taskID).SetAuthorID(uid).SetBody(req.Body).Save(c.Request.Context())
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, cm)
}
