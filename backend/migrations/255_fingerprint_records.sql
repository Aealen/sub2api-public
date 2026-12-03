-- 用户指纹检测记录（一次检测一行）。
--
-- 检测结果为封闭集统计指纹排名，仅保存摘要与完整分析快照供用户回看；
-- 不保存模型回复原文与任何凭据。analyze 成功后由服务端写入（不可由前端伪造）。

CREATE TABLE IF NOT EXISTS fingerprint_records (
    id               BIGSERIAL PRIMARY KEY,
    user_id          BIGINT NOT NULL,
    api_key_id       BIGINT,
    api_key_name     TEXT NOT NULL DEFAULT '',
    model            TEXT NOT NULL,
    prediction       TEXT NOT NULL DEFAULT '',
    prediction_name  TEXT NOT NULL DEFAULT '',
    family_prediction TEXT NOT NULL DEFAULT '',
    decision         TEXT NOT NULL,
    probability      DOUBLE PRECISION,
    used_outputs     INTEGER NOT NULL DEFAULT 0,
    total_outputs    INTEGER NOT NULL DEFAULT 0,
    result           JSONB,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 用户维度的最近记录查询
CREATE INDEX IF NOT EXISTS idx_fingerprint_records_user_created
    ON fingerprint_records (user_id, created_at DESC);

-- 全局时间序（后续清理/统计）
CREATE INDEX IF NOT EXISTS idx_fingerprint_records_created
    ON fingerprint_records (created_at DESC);

COMMENT ON TABLE fingerprint_records IS
    'User fingerprint detection records (one row per detection)';
COMMENT ON COLUMN fingerprint_records.model IS 'Requested model id';
COMMENT ON COLUMN fingerprint_records.prediction IS 'Top matching model id from fingerprint analysis';
COMMENT ON COLUMN fingerprint_records.decision IS 'scored/partial/unscorable/not_model';
COMMENT ON COLUMN fingerprint_records.result IS 'Full analysis snapshot (candidate ranking, diagnostics)';
