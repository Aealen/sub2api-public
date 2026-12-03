-- 模型检测提示词模板（多版本，同 kind 内仅一行 active）。
--
-- 每次后台保存都是新增一行而非原地覆盖，便于回溯与回滚。
-- 当前仅 kind='drawing'（画图检测）。

CREATE TABLE IF NOT EXISTS fingerprint_prompt_templates (
    id          BIGSERIAL PRIMARY KEY,
    kind        VARCHAR(32)  NOT NULL,
    name        VARCHAR(200) NOT NULL DEFAULT '',
    content     TEXT         NOT NULL,
    version     INTEGER      NOT NULL DEFAULT 1,
    active      BOOLEAN      NOT NULL DEFAULT false,
    created_by  BIGINT       NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_fingerprint_prompt_kind_active
    ON fingerprint_prompt_templates (kind, active);

CREATE INDEX IF NOT EXISTS idx_fingerprint_prompt_kind_version
    ON fingerprint_prompt_templates (kind, version);

COMMENT ON TABLE fingerprint_prompt_templates IS
    'Model detection prompt templates (versioned; one active row per kind)';
COMMENT ON COLUMN fingerprint_prompt_templates.kind IS 'Prompt usage: drawing (pelican drawing check)';
COMMENT ON COLUMN fingerprint_prompt_templates.active IS 'Whether this version is currently in use (unique per kind)';

-- 初始版本 v1：当前线上使用的画图检测提示词。
INSERT INTO fingerprint_prompt_templates (kind, name, content, version, active, created_by)
SELECT 'drawing', 'v1 初始版本（明确翅膀扶把与部件）',
'请创建一个完整、独立运行的HTML文件，使用SVG绘制一只正在骑自行车的鹈鹕，并制作成二维动画。
要求鹈鹕和自行车都能清晰辨认，车轮持续转动，鹈鹕的双腿能够自然地踩动踏板，身体、车轮、踏板之间的运动关系合理协调。
所有代码都包含在同一个HTML文件中，不依赖外部图片或动画素材，打开浏览器即可直接查看动画效果。
输出要求：
- 只输出完整的 HTML 代码，不要用 Markdown 代码围栏包裹，不要附加任何解释说明。
- 鹈鹕需画出明显的翅膀并向前伸扶住车把，双脚踩在踏板上，喙与喉囊清晰可辨。
- 页面背景为白色，图形居中并完整可见。
- 不引用任何外部图片、字体、脚本或其他资源。',
1, true, 0
WHERE NOT EXISTS (
    SELECT 1 FROM fingerprint_prompt_templates WHERE kind = 'drawing'
);
