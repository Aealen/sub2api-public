package handler

import (
	"log/slog"
	"strconv"
	"time"

	lmfpd "github.com/Ikaleio/lm-detector/sdk/go"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// FingerprintHandler 处理用户侧「指纹检测」接口（挑战下发 + 指纹分析）。
//
// 模型调用由前端持用户密钥直调网关（照常计费、计费落用户密钥），本 handler
// 只做无状态的纯计算，不触碰任何上游凭据。
type FingerprintHandler struct {
	fingerprintService *service.FingerprintService
	// promptService 提供管理员可编辑的画图检测提示词（随 info 下发）。
	promptService *service.FingerprintPromptService
}

// NewFingerprintHandler 创建指纹检测 handler。
func NewFingerprintHandler(
	fingerprintService *service.FingerprintService,
	promptService *service.FingerprintPromptService,
) *FingerprintHandler {
	return &FingerprintHandler{
		fingerprintService: fingerprintService,
		promptService:      promptService,
	}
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

// fingerprintAnalyzeRequest 分析请求体。Model 仅用于前端展示对照，不参与指纹计算；
// APIKeyID/APIKeyName 为检测所用密钥的快照（可选，写入检测记录）；
// Prompts 为检测入参提示词（与 outputs 一一对应，供全站概览气泡展示）。
type fingerprintAnalyzeRequest struct {
	Model      string                     `json:"model"`
	APIKeyID   int64                      `json:"api_key_id"`
	APIKeyName string                     `json:"api_key_name"`
	Outputs    []fingerprintAnalyzeOutput `json:"outputs"`
	Prompts    []string                   `json:"prompts"`
}

// fingerprintInfoDTO 参考数据版本与提示词信息。
type fingerprintInfoDTO struct {
	BuiltAt string `json:"built_at"`
	// DrawingPrompt 画图检测提示词（管理员后台可编辑，实时读库）。
	DrawingPrompt string `json:"drawing_prompt"`
	// DrawingPromptVersion 提示词版本号；0 表示使用内置兜底文案。
	DrawingPromptVersion int `json:"drawing_prompt_version"`
}

// GetInfo 返回参考数据版本与当前画图提示词（供页面展示数据新鲜度与提示词）。
// GET /api/v1/fingerprint/info
func (h *FingerprintHandler) GetInfo(c *gin.Context) {
	builtAt, err := h.fingerprintService.BuiltAt(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	// 提示词读取失败不阻塞 info 返回：回退到内置文案，保证页面可用。
	drawingPrompt := service.DefaultDrawingPrompt()
	drawingPromptVersion := 0
	if h.promptService != nil {
		if content, version, pErr := h.promptService.GetActivePrompt(c.Request.Context(), service.FingerprintPromptKindDrawing); pErr == nil && content != "" {
			drawingPrompt = content
			drawingPromptVersion = version
		}
	}
	response.Success(c, fingerprintInfoDTO{
		BuiltAt:              builtAt,
		DrawingPrompt:        drawingPrompt,
		DrawingPromptVersion: drawingPromptVersion,
	})
}

// Analyze 对模型回复做指纹排名，返回 lmfpd.Analysis（全字段 snake_case，直接透传）。
// 分析成功后保存一条检测记录（best effort，不影响结果返回）。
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

	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok && subject.UserID > 0 {
		if saveErr := h.fingerprintService.SaveRecord(c.Request.Context(), service.FingerprintRecordInput{
			UserID:       subject.UserID,
			APIKeyID:     req.APIKeyID,
			APIKeyName:   req.APIKeyName,
			Model:        req.Model,
			TotalOutputs: len(outputs),
			Prompts:      req.Prompts,
		}, analysis); saveErr != nil {
			slog.Warn("fingerprint_save_record_failed", "error", saveErr, "user_id", subject.UserID)
		}
	}

	response.Success(c, analysis)
}

// fingerprintRecordDTO 检测记录条目（列表展示用，result 为完整分析快照）。
type fingerprintRecordDTO struct {
	ID               int64          `json:"id"`
	Kind             string         `json:"kind"`
	APIKeyName       string         `json:"api_key_name"`
	Model            string         `json:"model"`
	Prediction       string         `json:"prediction"`
	PredictionName   string         `json:"prediction_name"`
	FamilyPrediction string         `json:"family_prediction"`
	Decision         string         `json:"decision"`
	Probability      *float64       `json:"probability"`
	UsedOutputs      int            `json:"used_outputs"`
	TotalOutputs     int            `json:"total_outputs"`
	CreatedAt        time.Time      `json:"created_at"`
	Result           map[string]any `json:"result,omitempty"`
	// UserEmailMasked 检测人脱敏邮箱（仅全站概览返回）。
	UserEmailMasked string `json:"user_email_masked,omitempty"`
}

// fingerprintDrawingRecordRequest 画图检测记录提交体（前端生成成功/失败后调用）。
type fingerprintDrawingRecordRequest struct {
	Model      string `json:"model"`
	APIKeyID   int64  `json:"api_key_id"`
	APIKeyName string `json:"api_key_name"`
	Prompt     string `json:"prompt"`
	Output     string `json:"output"`
	// Error 画图失败原因（成功为空）；失败记录同样落库用于健康度判断。
	Error string `json:"error"`
}

// SaveDrawingRecord 保存一次画图检测（鹈鹕绘制）记录。
// POST /api/v1/fingerprint/drawing-record
func (h *FingerprintHandler) SaveDrawingRecord(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "Authentication required")
		return
	}
	var req fingerprintDrawingRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	if req.Model == "" || (req.Output == "" && req.Error == "") {
		response.BadRequest(c, "model and output/error are required")
		return
	}
	if len(req.Output) > 512*1024 {
		response.BadRequest(c, "output too large")
		return
	}
	if err := h.fingerprintService.SaveDrawingRecord(c.Request.Context(), service.FingerprintDrawingInput{
		UserID:     subject.UserID,
		APIKeyID:   req.APIKeyID,
		APIKeyName: req.APIKeyName,
		Model:      req.Model,
		Prompt:     req.Prompt,
		Output:     req.Output,
		Error:      req.Error,
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"saved": true})
}

// fingerprintOverviewGroupDTO 全站记录按分组聚合的条目。
type fingerprintOverviewGroupDTO struct {
	GroupID   int64                  `json:"group_id"`
	GroupName string                 `json:"group_name"`
	Records   []fingerprintRecordDTO `json:"records"`
}

// ListOverview 返回全站最近的检测记录（按分组聚合，供健康度概览）。
// 全站视图不返回密钥名称（脱敏），只暴露分组、模型与结果。
// GET /api/v1/fingerprint/overview
func (h *FingerprintHandler) ListOverview(c *gin.Context) {
	if _, ok := middleware.GetAuthSubjectFromContext(c); !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}
	limit := 120
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 300 {
			limit = n
		}
	}
	groups, err := h.fingerprintService.ListOverview(c.Request.Context(), limit)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]fingerprintOverviewGroupDTO, 0, len(groups))
	for _, g := range groups {
		records := make([]fingerprintRecordDTO, 0, len(g.Records))
		for _, item := range g.Records {
			r := item.Record
			dto := fingerprintRecordDTO{
				ID:               r.ID,
				Kind:             r.Kind,
				Model:            r.Model,
				Prediction:       r.Prediction,
				PredictionName:   r.PredictionName,
				FamilyPrediction: r.FamilyPrediction,
				Decision:         r.Decision,
				UsedOutputs:      r.UsedOutputs,
				TotalOutputs:     r.TotalOutputs,
				CreatedAt:        r.CreatedAt,
				UserEmailMasked:  item.UserEmailMasked,
			}
			if r.Probability != nil {
				dto.Probability = r.Probability
			}
			if r.Result != nil {
				dto.Result = r.Result
			}
			records = append(records, dto)
		}
		out = append(out, fingerprintOverviewGroupDTO{
			GroupID:   g.GroupID,
			GroupName: g.GroupName,
			Records:   records,
		})
	}
	response.Success(c, out)
}

// ListRecords 返回当前用户最近的检测记录（新到旧，默认 20 条）。
// GET /api/v1/fingerprint/records
func (h *FingerprintHandler) ListRecords(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "Authentication required")
		return
	}
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	records, err := h.fingerprintService.ListRecords(c.Request.Context(), subject.UserID, limit)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]fingerprintRecordDTO, 0, len(records))
	for _, r := range records {
		dto := fingerprintRecordDTO{
			ID:               r.ID,
			Kind:             r.Kind,
			APIKeyName:       r.APIKeyName,
			Model:            r.Model,
			Prediction:       r.Prediction,
			PredictionName:   r.PredictionName,
			FamilyPrediction: r.FamilyPrediction,
			Decision:         r.Decision,
			UsedOutputs:      r.UsedOutputs,
			TotalOutputs:     r.TotalOutputs,
			CreatedAt:        r.CreatedAt,
		}
		if r.Probability != nil {
			dto.Probability = r.Probability
		}
		if r.Result != nil {
			dto.Result = r.Result
		}
		out = append(out, dto)
	}
	response.Success(c, out)
}
