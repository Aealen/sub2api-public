package service

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	lmfpd "github.com/Ikaleio/lm-detector/sdk/go"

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
// 这里只做纯计算：挑战生成与指纹分析。无状态、无存储、不触碰上游凭据。
type FingerprintService struct {
	dataDir string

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
// 下次调用重新尝试。
func NewFingerprintService(cfg *config.Config) *FingerprintService {
	var dataDir string
	if cfg != nil {
		dataDir = cfg.Pricing.DataDir
	}
	return &FingerprintService{dataDir: dataDir}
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
