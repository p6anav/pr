package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary List notifications for current user
// @Tags notifications
// @Security BearerAuth
// @Router /notifications [get]
func (h *Handler) ListNotifications(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	uid := c.GetInt(middleware.CtxUserID)
	items, _ := h.R.ListNotifications(c.Request.Context(), tid, uid, c.Query("unread") == "true")
	response.OK(c, gin.H{"items": items})
}

// @Summary Mark notification read
// @Tags notifications
// @Security BearerAuth
// @Router /notifications/{id}/read [patch]
func (h *Handler) MarkNotificationRead(c *gin.Context) {
	uid := c.GetInt(middleware.CtxUserID)
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.S.MarkNotificationRead(c.Request.Context(), uid, id); err != nil {
		response.NotFound(c, "not found")
		return
	}
	response.OK(c, gin.H{"ok": true})
}
