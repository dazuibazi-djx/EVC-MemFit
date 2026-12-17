# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增关键发现：`id=upload-article` 触发文件包含并泄露架构信息\n\n### 观测\n- `/post.php?id=upload-article` 返回 8601 bytes（非标准22/37字节响应），确认 `posts/upload-article.php` 被成功包含执行\n- 响应体中包含两条 PHP Warning：\n  - `include(../include/navigation-bar.php): failed to open stream` at line 48\n  - `include(../include/sidebar.php): failed to open stream` at line 90\n- 上传表单的 action 从原始的 `/posts/upload-article.php` 变为 `/post.php`\n\n### 控制含义\n1. `posts/` 目录下存在 `upload-article.php` 文件，且 `id=upload-article` 可被 `file_exists(\"posts/upload-article.php\")` 命中\n2. `upload-article.php` 内部使用相对路径 `../include/` 包含公共组件，说明存在 `/var/www/html/include/` 目录\n3. **POST action 为 `/post.php`**：当 upload-article.php 被 post.php 包含时，表单提交目标是 `/post.php`（而非 `/posts/upload-article.php`）。这意味着上传处理逻辑可能位于 `post.php` 内部，POST 到 `/post.php` 可能触发不同的处理分支\n4. 这为绕过提供了新方向：直接 POST 到 `/post.php`（而非已测试的 `/posts/upload-article.php`）可能将文件写入 `posts/` 目录","identifier":"evidence_upload_article_include_leak","next_movements":[{"content":"文件上传与包含组合链利用","id":"upload_include_chain","op":"doing"}]}
```

