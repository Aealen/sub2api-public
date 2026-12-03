-- 画图检测提示词 v1 补充技术约束：禁止 <script>，改用 SVG 原生动画或 CSS。
--
-- 背景：页面在 iframe sandbox 中渲染，CSP 会拦截内联脚本。实测部分模型产出的
-- HTML 完全依赖 <script> 驱动动画，被拦截后画面静止。该约束补进提示词，
-- 让模型改用 <animate>/<animateTransform> 或 @keyframes。
--
-- 只更新当前启用版本的内容（不新增版本），避免影响版本号语义。

UPDATE fingerprint_prompt_templates
SET content = content || '
- 动画必须使用 SVG 原生动画（<animate> / <animateTransform>）或 CSS @keyframes 实现，禁止使用 <script> 标签——页面在沙箱中运行，内联脚本会被安全策略拦截导致动画失效。',
    updated_at = now()
WHERE kind = 'drawing'
  AND active = true
  AND content NOT LIKE '%禁止使用 <script>%';
