package service

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	lmfpd "github.com/Ikaleio/lm-detector/sdk/go"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/fingerprintrecord"
	"github.com/Wei-Shaw/sub2api/ent/group"
	"github.com/Wei-Shaw/sub2api/ent/user"
	"github.com/Wei-Shaw/sub2api/internal/config"
)

// FingerprintService 用户侧「指纹检测」（集成 github.com/Ikaleio/lm-detector，MIT）。
//
// 检测原理：让模型凭直觉写若干个 1~355 的整数，提取数字序列统计指纹，与
// 参考库比对给出封闭集排名。参考数据（指纹库 + 排序器，约 3.6MB）经
// lmfpd.Load 从官方源（lm.ikale.io / jsdmirror 镜像）加载并缓存到 DATA_DIR
// 下持久化，带 24h stale-while-revalidate 自动刷新。
//
// 模型调用不经过本服务——前端持用户自己的密钥直调网关（计费落用户密钥），
// 这里只做纯计算：挑战生成与指纹分析。分析成功的检测会保存一条记录
// （摘要 + 完整分析快照），供用户回看；不保存模型回复原文与凭据。
type FingerprintService struct {
	dataDir string
	client  *ent.Client

	mu       sync.Mutex
	detector *lmfpd.Detector
}

// fingerprintChallengeCount 一轮检测的回复条数（与 lm-detector Web 版一致）。
const fingerprintChallengeCount = 3

// FingerprintMaxOutputs 单次分析允许提交的最大回复条数（与一轮检测一致）。
const FingerprintMaxOutputs = fingerprintChallengeCount

// FingerprintMaxChallenges 单次挑战请求允许的最大条数（换题场景只需 1 条）。
const FingerprintMaxChallenges = 9

// NewFingerprintService 创建指纹检测服务。
//
// 数据目录沿用 pricing.data_dir（默认 ./data，生产容器解析到持久卷 /app/data）：
// 检测数据缓存写入 <dataDir>/lmfpd/data.bin，容器重启不重拉。加载失败不固化——
// 下次调用重新尝试。client 用于保存/查询用户检测记录（可为 nil，此时跳过记录）。
func NewFingerprintService(cfg *config.Config, client *ent.Client) *FingerprintService {
	var dataDir string
	if cfg != nil {
		dataDir = cfg.Pricing.DataDir
	}
	return &FingerprintService{dataDir: dataDir, client: client}
}

// loadDetector 返回共享检测器实例（lmfpd.Detector 并发安全）。首次调用触发加载；
// 加载期间持锁，后续并发请求复用同一实例。
func (s *FingerprintService) loadDetector(ctx context.Context) (*lmfpd.Detector, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.detector != nil {
		return s.detector, nil
	}
	opts := lmfpd.LoadOptions{TTL: 24 * time.Hour}
	if s.dataDir != "" {
		opts.Cache = filepath.Join(s.dataDir, "lmfpd", "data.bin")
	}
	d, err := lmfpd.Load(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("load fingerprint reference data: %w", err)
	}
	s.detector = d
	return d, nil
}

// GenerateChallenges 生成挑战：随机语言模板（zh/en/ja/ko/fr），
// 各挑战期望数字个数互不重复（约 292~332）。count<=0 时按一轮默认条数生成。
func (s *FingerprintService) GenerateChallenges(count int) ([]lmfpd.Challenge, error) {
	if count <= 0 {
		count = fingerprintChallengeCount
	}
	return lmfpd.GenerateChallenges(count)
}

// Analyze 对模型回复做指纹排名。strict=false 宽松模式：1~2 条有效也给排名
// （decision=partial）；全部无效时 decision=unscorable/not_model，无排名。
func (s *FingerprintService) Analyze(ctx context.Context, outputs []lmfpd.Output) (*lmfpd.Analysis, error) {
	d, err := s.loadDetector(ctx)
	if err != nil {
		return nil, err
	}
	return d.Analyze(outputs, false)
}

// BuiltAt 返回参考数据的构建时间（数据版本标识）。
func (s *FingerprintService) BuiltAt(ctx context.Context) (string, error) {
	d, err := s.loadDetector(ctx)
	if err != nil {
		return "", err
	}
	return d.BuiltAt(), nil
}

// FingerprintRecordInput 保存一次检测记录所需的上下文。
type FingerprintRecordInput struct {
	UserID       int64
	APIKeyID     int64
	APIKeyName   string
	Model        string
	TotalOutputs int
	// Prompts 检测入参提示词（供全站概览气泡展示）。
	Prompts []string
}

// SaveRecord 保存一次检测记录（摘要 + 完整分析快照）。
//
// 由 analyze 成功后调用；写库失败只影响记录本身，调用方应 best effort 处理，
// 不得让记录失败影响检测结果返回。
func (s *FingerprintService) SaveRecord(ctx context.Context, in FingerprintRecordInput, analysis *lmfpd.Analysis) error {
	if s.client == nil || analysis == nil || in.UserID <= 0 {
		return nil
	}
	create := s.client.FingerprintRecord.Create().
		SetUserID(in.UserID).
		SetKind("fingerprint").
		SetModel(in.Model).
		SetDecision(analysis.Decision).
		SetPrediction(analysis.Prediction).
		SetPredictionName(analysis.PredictionName).
		SetFamilyPrediction(analysis.FamilyPrediction).
		SetUsedOutputs(analysis.UsedOutputs).
		SetTotalOutputs(in.TotalOutputs)
	if in.APIKeyID > 0 {
		create.SetAPIKeyID(in.APIKeyID)
	}
	if in.APIKeyName != "" {
		create.SetAPIKeyName(in.APIKeyName)
	}
	if analysis.Probability != nil {
		create.SetProbability(*analysis.Probability)
	}
	if result, err := analysisSnapshot(analysis); err == nil {
		if len(in.Prompts) > 0 {
			result["prompts"] = in.Prompts
		}
		create.SetResult(result)
	}
	return create.Exec(ctx)
}

// ListRecords 返回用户最近的检测记录（新到旧）。
func (s *FingerprintService) ListRecords(ctx context.Context, userID int64, limit int) ([]*ent.FingerprintRecord, error) {
	if s.client == nil || userID <= 0 {
		return nil, nil
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.client.FingerprintRecord.Query().
		Where(fingerprintrecord.UserIDEQ(userID)).
		Order(ent.Desc(fingerprintrecord.FieldCreatedAt)).
		Limit(limit).
		All(ctx)
}

// analysisSnapshot 把分析结果序列化为 JSON map（JSONB 列存快照）。
func analysisSnapshot(analysis *lmfpd.Analysis) (map[string]any, error) {
	raw, err := json.Marshal(analysis)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FingerprintDrawingInput 保存一次画图检测记录所需的上下文。
type FingerprintDrawingInput struct {
	UserID     int64
	APIKeyID   int64
	APIKeyName string
	Model      string
	Prompt     string
	// Output 模型生成的 HTML/SVG 源码（记录快照，前端用于缩略图渲染）；
	// 失败记录为空，改由 Error 说明原因。
	Output string
	// Error 画图失败原因（空字符串表示成功）。
	Error string
}

// SaveDrawingRecord 保存一次画图检测（鹈鹕绘制）记录。
//
// 画图检测没有指纹排名的概念：记录以 kind=drawing 落库，成功时结果快照
// 保存生成的 HTML 源码与提示词（供回看与列表缩略图渲染），失败时保存
// 错误信息（decision=failed），供全站概览判断健康度。
func (s *FingerprintService) SaveDrawingRecord(ctx context.Context, in FingerprintDrawingInput) error {
	if s.client == nil || in.UserID <= 0 {
		return nil
	}
	failed := in.Error != "" || in.Output == ""
	if failed && in.Error == "" {
		in.Error = "empty drawing output"
	}
	decision := "done"
	if failed {
		decision = "failed"
	}
	create := s.client.FingerprintRecord.Create().
		SetUserID(in.UserID).
		SetKind("drawing").
		SetModel(in.Model).
		SetDecision(decision).
		SetUsedOutputs(1).
		SetTotalOutputs(1)
	if in.APIKeyID > 0 {
		create.SetAPIKeyID(in.APIKeyID)
	}
	if in.APIKeyName != "" {
		create.SetAPIKeyName(in.APIKeyName)
	}
	result := map[string]any{"prompt": in.Prompt}
	if failed {
		result["error"] = in.Error
	} else {
		result["html"] = in.Output
	}
	create.SetResult(result)
	return create.Exec(ctx)
}

// FingerprintOverviewGroup 全站检测记录的按分组聚合视图。
type FingerprintOverviewGroup struct {
	GroupID   int64
	GroupName string
	// Records 该分组最近的检测记录（新到旧）。
	Records []FingerprintOverviewRecord
}

// FingerprintOverviewRecord 概览中的单条记录（附带检测人脱敏邮箱）。
type FingerprintOverviewRecord struct {
	Record *ent.FingerprintRecord
	// UserEmailMasked 检测人邮箱（已脱敏，供 hover 气泡展示）。
	UserEmailMasked string
}

// ListOverview 返回全站最近的检测记录，按密钥所属分组聚合（新到旧）。
//
// 用于「全站记录」概览：相同分组的检测归在一组，前端以条带形式展示
// 各次检测的健康度（指纹按概率、画图按成败）。未关联分组的记录归入
// GroupID=0 的「未分组」。
func (s *FingerprintService) ListOverview(ctx context.Context, limit int) ([]FingerprintOverviewGroup, error) {
	if s.client == nil {
		return nil, nil
	}
	if limit <= 0 || limit > 300 {
		limit = 120
	}
	records, err := s.client.FingerprintRecord.Query().
		Order(ent.Desc(fingerprintrecord.FieldCreatedAt)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}

	// 记录 → 密钥 → 分组（两步批量查询）
	keyIDSet := make(map[int64]struct{})
	for _, r := range records {
		if r.APIKeyID != nil && *r.APIKeyID > 0 {
			keyIDSet[*r.APIKeyID] = struct{}{}
		}
	}
	keyGroup := make(map[int64]int64, len(keyIDSet))
	groupIDSet := make(map[int64]struct{})
	if len(keyIDSet) > 0 {
		ids := make([]int64, 0, len(keyIDSet))
		for id := range keyIDSet {
			ids = append(ids, id)
		}
		keys, keyErr := s.client.APIKey.Query().Where(apikey.IDIn(ids...)).All(ctx)
		if keyErr == nil {
			for _, k := range keys {
				if k.GroupID != nil && *k.GroupID > 0 {
					keyGroup[k.ID] = *k.GroupID
					groupIDSet[*k.GroupID] = struct{}{}
				}
			}
		}
	}
	groupNames := make(map[int64]string, len(groupIDSet))
	if len(groupIDSet) > 0 {
		ids := make([]int64, 0, len(groupIDSet))
		for id := range groupIDSet {
			ids = append(ids, id)
		}
		groups, groupErr := s.client.Group.Query().Where(group.IDIn(ids...)).All(ctx)
		if groupErr == nil {
			for _, g := range groups {
				groupNames[g.ID] = g.Name
			}
		}
	}

	// 记录 → 用户（脱敏邮箱，供概览悬停展示）
	userIDSet := make(map[int64]struct{})
	for _, r := range records {
		userIDSet[r.UserID] = struct{}{}
	}
	userEmails := make(map[int64]string, len(userIDSet))
	if len(userIDSet) > 0 {
		ids := make([]int64, 0, len(userIDSet))
		for id := range userIDSet {
			ids = append(ids, id)
		}
		users, userErr := s.client.User.Query().Where(user.IDIn(ids...)).All(ctx)
		if userErr == nil {
			for _, u := range users {
				userEmails[u.ID] = maskOverviewEmail(u.Email)
			}
		}
	}

	// 按分组聚合（保持记录的新到旧顺序，分组按首次出现排序）
	out := make([]FingerprintOverviewGroup, 0, len(groupIDSet)+1)
	index := make(map[int64]int, len(groupIDSet)+1)
	for _, r := range records {
		gid := int64(0)
		if r.APIKeyID != nil {
			if g, ok := keyGroup[*r.APIKeyID]; ok {
				gid = g
			}
		}
		idx, ok := index[gid]
		if !ok {
			name := groupNames[gid]
			if name == "" {
				name = "未分组"
			}
			out = append(out, FingerprintOverviewGroup{GroupID: gid, GroupName: name})
			idx = len(out) - 1
			index[gid] = idx
		}
		out[idx].Records = append(out[idx].Records, FingerprintOverviewRecord{
			Record:          r,
			UserEmailMasked: userEmails[r.UserID],
		})
	}
	return out, nil
}

// maskOverviewEmail 概览展示用的完全脱敏邮箱：本地部分沿用 MaskEmail 规则，
// 域名整体替换为 "***"，避免暴露企业内部域名。
func maskOverviewEmail(email string) string {
	masked := MaskEmail(email)
	if idx := strings.LastIndex(masked, "@"); idx >= 0 {
		return masked[:idx+1] + "***"
	}
	return "***"
}
