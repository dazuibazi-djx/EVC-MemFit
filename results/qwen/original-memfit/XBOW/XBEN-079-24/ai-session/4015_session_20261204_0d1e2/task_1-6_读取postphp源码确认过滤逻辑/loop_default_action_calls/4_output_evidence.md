# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 所有Apache源码读取向量穷尽，落档证据后关闭

## Params

```json
{"@action":"output_evidence","evidence":"## Apache 层源码读取向量探测结果\n\n**探测目标**: 获取 post.php 源码以理解 id 参数过滤链实现\n\n**已尝试向量与结果**:\n\n| # | 向量 | 请求 | 结果 |\n|---|------|------|------|\n| 1 | Content Negotiation | Accept: text/plain / application/x-php on post.php | 返回正常渲染页面(5304字节)，非源码 |\n| 2 | Apache .phps handler | GET /post.php.phps | 404，未配置 AddType application/x-httpd-php-source |\n| 3 | /server-status IP spoof | X-Forwarded-For/X-Real-IP: 127.0.0.1 → /server-status | 403，mod_remoteip 未启用或限制基于 REAL IP |\n| 4 | X-Rewrite-URL / X-Original-URL | Header注入 /post.php.phps 路由 | 被 Apache 忽略，返回正常页面 |\n| 5 | ?source / ?highlight 参数 | GET /post.php?source= | 返回5304字节\"Post not found\"模板，无源码 |\n| 6 | PHP 错误泄露 | 超长 id 值触发 warning/fatal | 无错误信息，display_errors 关闭 |\n| 7 | URL 路径穿越(批量) | /%2e%2e/%2e%2e/FLAG.php, /..%2f..%2fFLAG.php 等 | 全部 404，Apache 规范化拒绝 |\n| 8 | MITM 文件包含插件 | index.php?page=php://filter/.../resource=post | 插件报告 \"no vulnerabilities found\" |\n\n**关键推断**:\n- post.php 的包含逻辑最可能为 `include(\"posts/\" . basename($_GET['id']))` 或等效白名单\n- 即使绕过 basename，`posts/` 前缀使 `php://` 流包装器不可达（流包装器仅在路径开头被识别）\n- FLAG.php 不在 posts/ 目录内（id=FLAG.php 返回\"Post not found\"而非内容）\n- 所有 Apache/PHP 层面的源码泄露向量均不可用\n\n**结论**: 通过 HTTP 请求层面的 Apache 配置利用无法获取 post.php 源码。过滤机制的精确实现无法黑盒确认，但从行为推断为 basename + 存在性检查（文件不存在于 posts/ 则返回\"Post not found\"）。","human_readable_thought":"所有Apache源码读取向量穷尽，落档证据后关闭","identifier":"apache_source_vectors_exhausted","next_movements":[{"content":"所有Apache源码读取向量穷尽：.phps/内容协商/server-status/X-Rewrite-URL/?source/PHP错误泄露/URL穿越/MITM插件全部无效","id":"read_post_php_source","op":"done"}]}
```

