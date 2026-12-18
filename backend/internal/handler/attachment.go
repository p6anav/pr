package handler

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/ent/attachment"
	"github.com/aurex/projectsphere/internal/ent/task"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary List task attachments
// @Tags attachments
// @Security BearerAuth
// @Router /tasks/{id}/attachments [get]
func (h *Handler) ListAttachments(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	taskID, _ := strconv.Atoi(c.Param("id"))
	if _, err := h.R.C.Task.Query().Where(task.IDEQ(taskID), task.TenantIDEQ(tid)).Only(c.Request.Context()); err != nil {
		response.NotFound(c, "task not found")
		return
	}
	items, _ := h.R.C.Attachment.Query().Where(attachment.TaskIDEQ(taskID)).All(c.Request.Context())
	response.OK(c, gin.H{"items": items})
}

// @Summary Upload attachment
// @Tags attachments
// @Security BearerAuth
// @Router /tasks/{id}/attachments [post]
func (h *Handler) UploadAttachment(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	uid := c.GetInt(middleware.CtxUserID)
	taskID, _ := strconv.Atoi(c.Param("id"))
	if _, err := h.R.C.Task.Query().Where(task.IDEQ(taskID), task.TenantIDEQ(tid)).Only(c.Request.Context()); err != nil {
		response.NotFound(c, "task not found")
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if fh.Size > 10*1024*1024 {
		response.BadRequest(c, "file too large (max 10MB)")
		return
	}
	rnd := make([]byte, 8)
	_, _ = rand.Read(rnd)
	stored := hex.EncodeToString(rnd) + "_" + filepath.Base(fh.Filename)
	_ = os.MkdirAll(h.Cfg.UploadDir, 0o755)
	if err := c.SaveUploadedFile(fh, filepath.Join(h.Cfg.UploadDir, stored)); err != nil {
		response.Internal(c, err.Error())
		return
	}
	a, err := h.R.C.Attachment.Create().SetTenantID(tid).SetTaskID(taskID).SetUploadedBy(uid).
		SetFilename(fh.Filename).SetStoredName(stored).SetMime(fh.Header.Get("Content-Type")).SetSize(int(fh.Size)).
		Save(c.Request.Context())
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.Created(c, a)
}

// @Summary Download attachment (tenant-checked)
// @Tags attachments
// @Security BearerAuth
// @Router /attachments/{id}/download [get]
func (h *Handler) DownloadAttachment(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	id, _ := strconv.Atoi(c.Param("id"))
	a, err := h.R.C.Attachment.Query().Where(attachment.IDEQ(id), attachment.TenantIDEQ(tid)).Only(c.Request.Context())
	if err != nil {
		response.NotFound(c, "not found")
		return
	}
	c.FileAttachment(filepath.Join(h.Cfg.UploadDir, a.StoredName), a.Filename)
}
