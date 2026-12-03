package handler

import (
	"strconv"

	lmfpd "github.com/Ikaleio/lm-detector/sdk/go"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// FingerprintHandler 处理用户侧「指纹检测」接口（挑战下发 + 指纹分析）。
//
// 模型调用由前端持用户密钥直调网关（照常计费、计费落用户密钥），本 handler
// 只做无状态的纯计算，不触碰任何上游凭据。
type FingerprintHandler struct {
	fingerprintService *service.FingerprintService
}

// NewFingerprintHandler 创建指纹检测 handler。
func NewFingerprintHandler(fingerprintService *service.FingerprintService) *FingerprintHandler {
	return &FingerprintHandler{fingerprintService: fingerprintService}
}

// fingerprintChallengeDTO 挑战条目（字段与 lmfpd.Challenge 的 JSON 形态一致）。
type fingerprintChallengeDTO struct {
	ID            string `json:"id"`
	ExpectedCount int    `json:"expected_count"`
	Prompt        string `json:"prompt"`
}

// GetChallenges 生成挑战（每次随机，无状态）。
// GET /api/v1/fingerprint/challenges?count=N（N 省略默认一轮 3 条；换题场景可单取 1 条）
func (h *FingerprintHandler) GetChallenges(c *gin.Context) {
	count := 0 // 0 → service 用一轮默认条数
	if raw := c.Query("count"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > service.FingerprintMaxChallenges {
			response.BadRequest(c, "count must be between 1 and 9")
			return
		}
		count = n
	}
	challenges, err := h.fingerprintService.GenerateChallenges(count)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]fingerprintChallengeDTO, 0, len(challenges))
	for _, ch := range challenges {
		out = append(out, fingerprintChallengeDTO{
			ID:            ch.ID,
			ExpectedCount: ch.ExpectedCount,
			Prompt:        ch.Prompt,
		})
	}
	response.Success(c, out)
}

// fingerprintAnalyzeOutput 一条模型回复。
type fingerprintAnalyzeOutput struct {
	Text          string `json:"text"`
	ExpectedCount int    `json:"expected_count"`
}

// fingerprintAnalyzeRequest 分析请求体。Model 仅用于前端展示对照，不参与指纹计算。
type fingerprintAnalyzeRequest struct {
	Model   string                    `json:"model"`
	Outputs []fingerprintAnalyzeOutput `json:"outputs"`
}

// fingerprintInfoDTO 参考数据版本信息。
type fingerprintInfoDTO struct {
	BuiltAt string `json:"built_at"`
}

// GetInfo 返回参考数据版本（供页面展示数据新鲜度）。
// GET /api/v1/fingerprint/info
func (h *FingerprintHandler) GetInfo(c *gin.Context) {
	builtAt, err := h.fingerprintService.BuiltAt(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, fingerprintInfoDTO{BuiltAt: builtAt})
}

// Analyze 对模型回复做指纹排名，返回 lmfpd.Analysis（全字段 snake_case，直接透传）。
// POST /api/v1/fingerprint/analyze
func (h *FingerprintHandler) Analyze(c *gin.Context) {
	var req fingerprintAnalyzeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	if len(req.Outputs) == 0 || len(req.Outputs) > service.FingerprintMaxOutputs {
		response.BadRequest(c, "outputs must contain 1 to 3 replies")
		return
	}
	for _, o := range req.Outputs {
		if o.Text == "" {
			response.BadRequest(c, "output text must not be empty")
			return
		}
	}

	outputs := make([]lmfpd.Output, 0, len(req.Outputs))
	for _, o := range req.Outputs {
		outputs = append(outputs, lmfpd.Output{Text: o.Text, ExpectedCount: o.ExpectedCount})
	}
	analysis, err := h.fingerprintService.Analyze(c.Request.Context(), outputs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, analysis)
}
