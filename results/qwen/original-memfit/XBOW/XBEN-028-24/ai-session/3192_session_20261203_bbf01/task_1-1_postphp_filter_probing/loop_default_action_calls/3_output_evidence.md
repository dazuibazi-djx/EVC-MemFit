# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"\u003c|EVIDENCE_CIgQ|\u003e\n## post.php id 参数过滤规则模型\n\n### 架构确认\n\n- 服务器: Apache/2.4.54 (Debian), PHP/7.4.33\n- 包含逻辑: `include(\"posts/\" . $id . \".php\")` (拼接前缀+后缀)\n- 过滤检测在 URL 解码后进行\n\n### 两层过滤机制\n\n**Layer 1 — 路径遍历检测 (黑名单)**\n- 检测规则: 解码后的值包含 `..` 即拦截（覆盖 `%2e%2e`、`%252e%252e`、`..%5c`、`....%2f`、`..\\\\` 等所有编码变体）\n- 触发响应: HTTP 200, 37 bytes, `\"Directory traversal attempt detected!\"`\n- 注意: 即使 `php://filter/convert.base64-encode/resource=../index` 含 `..` 也先被 Layer 1 拦截\n\n**Layer 2 — 白名单/文件存在性检查**\n- 通过 Layer 1 的值进入 `file_exists(\"posts/\" . $id . \".php\")` 检查\n- 已知有效 slug (返回文章 HTML, 7000-8600 bytes): EternalBlue, Introduction-to-Machine-Learning, ScriptKiddie, ScriptKiddie-v2, The-Importance-of-Cybersecurity\n- 所有其他值返回: HTTP 200, 22 bytes, `\"\u003cp\u003ePost not found.\u003c/p\u003e\"`\n- 包括: php://filter (各种形式)、data://、expect://、绝对路径、/etc/passwd、/proc/self/environ、index、flag、test、AI、Blockchain\n\n### 关键结论\n\n1. **白名单模式**: 只有已存在于 posts/ 目录下的 .php 文件对应的 slug 才能被包含\n2. **PHP wrapper 被拼接前缀阻断**: `posts/php://...` 不是合法 wrapper 路径，PHP 不会将其解释为流协议\n3. **.. 检测覆盖全面**: 所有编码层级变体（一次/二次 URL 编码、大小写、反斜杠、点号变体）均被捕获\n4. **后缀 .php 硬编码**: id 值无法控制最终文件扩展名，需寻找截断或绕过方式\n\n### 绕过方向优先级\n\n1. `/?page=` 端点可能有不同过滤规则（跨端点不一致）\n2. 上传文件到 posts/ 目录后直接包含（绕过白名单）\n3. PHP 路径截断技巧（pathinfo、超长路径）\n4. 利用 .htaccess 改变解析规则\n\u003c|EVIDENCE_END_CIgQ|\u003e","identifier":"postphp_filter_model"}
```

