package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// FingerprintPromptHandler 管理检测提示词模板（多版本 + 启用/回滚）。
type FingerprintPromptHandler struct {
	promptService *service.FingerprintPromptService
}

// NewFingerprintPromptHandler 创建提示词模板 handler。
func NewFingerprintPromptHandler(promptService *service.FingerprintPromptService) *FingerprintPromptHandler {
	return &FingerprintPromptHandler{promptService: promptService}
}

// fingerprintPromptKind 解析并校验 kind 查询参数（默认 drawing）。
func fingerprintPromptKind(c *gin.Context) string {
	kind := c.DefaultQuery("kind", service.FingerprintPromptKindDrawing)
	if kind == "" {
		return service.FingerprintPromptKindDrawing
	}
	return kind
}

// ListPrompts 返回指定用途的全部历史版本（新到旧）。
// GET /api/v1/admin/fingerprint/prompts?kind=drawing
func (h *FingerprintPromptHandler) ListPrompts(c *gin.Context) {
	kind := fingerprintPromptKind(c)
	versions, err := h.promptService.ListVersions(c.Request.Context(), kind)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	activeContent, activeVersion, err := h.promptService.GetActivePrompt(c.Request.Context(), kind)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"kind":            kind,
		"versions":        versions,
		"active_content":  activeContent,
		"active_version":  activeVersion,
		"default_content": service.DefaultDrawingPrompt(),
	})
}

// CreatePromptRequest 新建提示词版本请求。
type CreatePromptRequest struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

// CreatePrompt 保存一个新版本并立即启用。
// POST /api/v1/admin/fingerprint/prompts
func (h *FingerprintPromptHandler) CreatePrompt(c *gin.Context) {
	var req CreatePromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	if req.Kind == "" {
		req.Kind = service.FingerprintPromptKindDrawing
	}
	var userID int64
	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok {
		userID = subject.UserID
	}
	created, err := h.promptService.CreateVersion(c.Request.Context(), req.Kind, req.Name, req.Content, userID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, created)
}

// ActivatePrompt 启用指定历史版本（回滚）。
// POST /api/v1/admin/fingerprint/prompts/:id/activate
func (h *FingerprintPromptHandler) ActivatePrompt(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "invalid prompt id")
		return
	}
	activated, err := h.promptService.ActivateVersion(c.Request.Context(), id)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, activated)
}
