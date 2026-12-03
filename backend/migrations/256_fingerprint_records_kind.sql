-- 检测记录新增类型字段：区分指纹检测（fingerprint）与画图检测（drawing）。
-- 画图检测记录的分析快照（result）中保存生成的 HTML/SVG 源码，前端用于缩略图展示。

ALTER TABLE fingerprint_records
    ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'fingerprint';

COMMENT ON COLUMN fingerprint_records.kind IS
    'Detection kind: fingerprint (statistical) | drawing (pelican render)';

CREATE INDEX IF NOT EXISTS idx_fingerprint_records_user_kind_created
    ON fingerprint_records (user_id, kind, created_at DESC);
