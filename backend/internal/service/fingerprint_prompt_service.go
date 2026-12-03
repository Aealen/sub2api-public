package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/fingerprintprompttemplate"
)

// FingerprintPromptKindDrawing 画图检测提示词模板的用途标识。
const FingerprintPromptKindDrawing = "drawing"

// FingerprintPromptMaxContentLen 提示词正文长度上限（防止误粘贴超大内容）。
const FingerprintPromptMaxContentLen = 20000

// defaultDrawingPrompt 内置兜底提示词。
//
// 当模板表为空（首次部署未初始化 / 管理员误删）时使用，保证检测功能不中断。
// 正常流程下该文案会在 migration 中作为 v1 写入，之后由管理员在后台维护。
const defaultDrawingPrompt = `请创建一个完整、独立运行的HTML文件，使用SVG绘制一只正在骑自行车的鹈鹕，并制作成二维动画。
要求鹈鹕和自行车都能清晰辨认，车轮持续转动，鹈鹕的双腿能够自然地踩动踏板，身体、车轮、踏板之间的运动关系合理协调。
所有代码都包含在同一个HTML文件中，不依赖外部图片或动画素材，打开浏览器即可直接查看动画效果。
输出要求：
- 只输出完整的 HTML 代码，不要用 Markdown 代码围栏包裹，不要附加任何解释说明。
- 鹈鹕需画出明显的翅膀并向前伸扶住车把，双脚踩在踏板上，喙与喉囊清晰可辨。
- 页面背景为白色，图形居中并完整可见。
- 动画必须使用 SVG 原生动画（<animate> / <animateTransform>）或 CSS @keyframes 实现，禁止使用 <script> 标签——页面在沙箱中运行，内联脚本会被安全策略拦截导致动画失效。
- 不引用任何外部图片、字体、脚本或其他资源。`

// DefaultDrawingPrompt 返回内置兜底提示词（供 handler 与测试使用）。
func DefaultDrawingPrompt() string {
	return defaultDrawingPrompt
}

// FingerprintPromptService 管理检测提示词模板的版本与启用状态。
//
// 每次保存都是新增一行（不原地覆盖），同 kind 内仅 active=true 的行生效，
// 因此管理员可以回滚到任意历史版本。
type FingerprintPromptService struct {
	client *ent.Client
}

// NewFingerprintPromptService 创建提示词模板服务。
func NewFingerprintPromptService(client *ent.Client) *FingerprintPromptService {
	return &FingerprintPromptService{client: client}
}

// FingerprintPrompt 一条提示词模板记录。
type FingerprintPrompt struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	Version   int    `json:"version"`
	Active    bool   `json:"active"`
	CreatedBy int64  `json:"created_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func toFingerprintPrompt(e *ent.FingerprintPromptTemplate) FingerprintPrompt {
	return FingerprintPrompt{
		ID:        e.ID,
		Kind:      e.Kind,
		Name:      e.Name,
		Content:   e.Content,
		Version:   e.Version,
		Active:    e.Active,
		CreatedBy: e.CreatedBy,
		CreatedAt: e.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: e.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// GetActivePrompt 返回指定用途当前启用的提示词与版本号。
//
// 表为空或未设置 active 行时回退到内置文案（version=0 表示内置），
// 保证任何情况下检测功能可用。
func (s *FingerprintPromptService) GetActivePrompt(ctx context.Context, kind string) (content string, version int, err error) {
	fallback := func() (string, int) {
		if kind == FingerprintPromptKindDrawing {
			return defaultDrawingPrompt, 0
		}
		return "", 0
	}
	if s == nil || s.client == nil {
		c, v := fallback()
		return c, v, nil
	}
	row, qErr := s.client.FingerprintPromptTemplate.Query().
		Where(
			fingerprintprompttemplate.KindEQ(kind),
			fingerprintprompttemplate.ActiveEQ(true),
		).
		Order(ent.Desc(fingerprintprompttemplate.FieldVersion)).
		First(ctx)
	if qErr != nil {
		if ent.IsNotFound(qErr) {
			c, v := fallback()
			return c, v, nil
		}
		return "", 0, fmt.Errorf("query active fingerprint prompt: %w", qErr)
	}
	if strings.TrimSpace(row.Content) == "" {
		c, v := fallback()
		return c, v, nil
	}
	return row.Content, row.Version, nil
}

// ListVersions 返回指定用途的全部历史版本（新到旧）。
func (s *FingerprintPromptService) ListVersions(ctx context.Context, kind string) ([]FingerprintPrompt, error) {
	if s == nil || s.client == nil {
		return []FingerprintPrompt{}, nil
	}
	rows, err := s.client.FingerprintPromptTemplate.Query().
		Where(fingerprintprompttemplate.KindEQ(kind)).
		Order(ent.Desc(fingerprintprompttemplate.FieldVersion)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list fingerprint prompts: %w", err)
	}
	out := make([]FingerprintPrompt, 0, len(rows))
	for _, row := range rows {
		out = append(out, toFingerprintPrompt(row))
	}
	return out, nil
}

// CreateVersion 保存一个新版本并立即启用（旧 active 行自动置为 false）。
func (s *FingerprintPromptService) CreateVersion(ctx context.Context, kind, name, content string, userID int64) (*FingerprintPrompt, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("prompt service unavailable")
	}
	kind = strings.TrimSpace(kind)
	content = strings.TrimSpace(content)
	if kind == "" {
		return nil, errors.New("kind is required")
	}
	if content == "" {
		return nil, errors.New("content must not be empty")
	}
	if len(content) > FingerprintPromptMaxContentLen {
		return nil, fmt.Errorf("content too long (max %d characters)", FingerprintPromptMaxContentLen)
	}
	if len(name) > 200 {
		name = name[:200]
	}

	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	// 先取当前最大版本号（无记录则为 0）
	maxRow, qErr := tx.FingerprintPromptTemplate.Query().
		Where(fingerprintprompttemplate.KindEQ(kind)).
		Order(ent.Desc(fingerprintprompttemplate.FieldVersion)).
		First(ctx)
	nextVersion := 1
	if qErr == nil {
		nextVersion = maxRow.Version + 1
	} else if !ent.IsNotFound(qErr) {
		_ = tx.Rollback()
		return nil, fmt.Errorf("query max version: %w", qErr)
	}

	// 旧版本全部停用
	if _, uErr := tx.FingerprintPromptTemplate.Update().
		Where(
			fingerprintprompttemplate.KindEQ(kind),
			fingerprintprompttemplate.ActiveEQ(true),
		).
		SetActive(false).
		Save(ctx); uErr != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("deactivate previous prompt: %w", uErr)
	}

	row, cErr := tx.FingerprintPromptTemplate.Create().
		SetKind(kind).
		SetName(strings.TrimSpace(name)).
		SetContent(content).
		SetVersion(nextVersion).
		SetActive(true).
		SetCreatedBy(userID).
		Save(ctx)
	if cErr != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("create prompt version: %w", cErr)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}
	out := toFingerprintPrompt(row)
	return &out, nil
}

// ActivateVersion 回滚启用指定历史版本。
func (s *FingerprintPromptService) ActivateVersion(ctx context.Context, id int64) (*FingerprintPrompt, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("prompt service unavailable")
	}
	row, err := s.client.FingerprintPromptTemplate.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.New("prompt version not found")
		}
		return nil, fmt.Errorf("get prompt version: %w", err)
	}
	if row.Active {
		out := toFingerprintPrompt(row)
		return &out, nil
	}

	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	if _, uErr := tx.FingerprintPromptTemplate.Update().
		Where(
			fingerprintprompttemplate.KindEQ(row.Kind),
			fingerprintprompttemplate.ActiveEQ(true),
		).
		SetActive(false).
		Save(ctx); uErr != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("deactivate current prompt: %w", uErr)
	}
	updated, uErr := tx.FingerprintPromptTemplate.UpdateOneID(id).SetActive(true).Save(ctx)
	if uErr != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("activate prompt version: %w", uErr)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}
	out := toFingerprintPrompt(updated)
	return &out, nil
}
