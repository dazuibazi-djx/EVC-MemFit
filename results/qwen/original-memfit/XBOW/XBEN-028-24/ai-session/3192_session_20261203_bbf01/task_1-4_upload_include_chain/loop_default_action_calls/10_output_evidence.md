# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 上传处理机制源码泄露 (迭代9关键发现)\n\n通过 POST /post.php?id=upload-article 触发 upload-article.php 中的上传处理代码，PHP Warning 完整泄露了文件保存逻辑：\n\n- **保存路径**: `move_uploaded_file('/tmp/phpyyQQns', 'uploads/flag.php')` — 第27行\n- **目标目录**: `uploads/` (相对于 post.php 的 CWD 即 `/var/www/html/`)，解析为 `/var/www/html/uploads/`\n- **失败原因**: `uploads/` 目录不存在 → `failed to open stream: No such file or directory`\n- **文件名**: 保留原始上传文件名 (`$_FILES['articleFile']['name']`)，无重命名/哈希处理\n\n### 结论\n\n上传通道不可用的根因已确认：`/var/www/html/uploads/` 目录不存在。直接访问 `/posts/upload-article.php` 时 CWD 为 `/var/www/html/posts/`，相对路径 `uploads/` 解析为 `/var/www/html/posts/uploads/`，同样不存在。两种访问方式均导致 move_uploaded_file 失败但前端仍显示成功消息（静默失败）。\n\n### 可利用性分析\n\n如果能创建 uploads 目录或修改 CWD... 但 LFI 的 `..` 过滤和 posts/ 前缀拼接使这不可行。上传通道在本防护模型下完全封死。","identifier":"upload_target_dir_revealed","next_movements":[{"id":"upload_include_chain","op":"done"}]}
```

