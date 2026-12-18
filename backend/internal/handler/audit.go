package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary List audit logs (tenant-scoped)
// @Tags audit
// @Security BearerAuth
// @Router /audit-logs [get]
func (h *Handler) ListAuditLogs(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	page, size := pageParams(c)
	items, total, err := h.R.ListAuditLogs(c.Request.Context(), tid, page, size)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"items": items, "total": total, "page": page, "page_size": size})
}
