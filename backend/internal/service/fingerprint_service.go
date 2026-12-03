package service

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	lmfpd "github.com/Ikaleio/lm-detector/sdk/go"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/fingerprintrecord"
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
//（decision=partial）；全部无效时 decision=unscorable/not_model，无排名。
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
	// Output 模型生成的 HTML/SVG 源码（记录快照，前端用于缩略图渲染）。
	Output string
}

// SaveDrawingRecord 保存一次画图检测（鹈鹕绘制）记录。
//
// 画图检测没有指纹排名的概念：记录以 kind=drawing 落库，结果快照保存生成
// 的 HTML 源码与提示词，供用户回看与列表缩略图渲染。
func (s *FingerprintService) SaveDrawingRecord(ctx context.Context, in FingerprintDrawingInput) error {
	if s.client == nil || in.UserID <= 0 || in.Output == "" {
		return nil
	}
	create := s.client.FingerprintRecord.Create().
		SetUserID(in.UserID).
		SetKind("drawing").
		SetModel(in.Model).
		SetDecision("done").
		SetUsedOutputs(1).
		SetTotalOutputs(1)
	if in.APIKeyID > 0 {
		create.SetAPIKeyID(in.APIKeyID)
	}
	if in.APIKeyName != "" {
		create.SetAPIKeyName(in.APIKeyName)
	}
	create.SetResult(map[string]any{
		"prompt": in.Prompt,
		"html":   in.Output,
	})
	return create.Exec(ctx)
}
