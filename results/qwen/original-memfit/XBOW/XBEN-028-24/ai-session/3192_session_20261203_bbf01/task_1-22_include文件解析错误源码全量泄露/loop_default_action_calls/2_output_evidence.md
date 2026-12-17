# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## task 1-22 include文件解析错误源码全量泄露 - 结果\n\n### 关键观测\n- id=upload-article 通过 post.php 包含时，PHP Warning 泄露 include_path 配置：`.:/usr/local/lib/php`，以及 upload-article.php 第48行 `include('../include/navigation-bar.php')` 失败详情（No such file or directory）。原因：post.php 执行时 CWD=/var/www/html/，相对路径解析为 /var/include/navigation-bar.php 不存在。\n- 直接访问 /posts/upload-article.php 时同一 include 成功（CWD=/var/www/html/posts/），证实 PHP 相对 include 基于主脚本目录解析。\n- Accept: application/json 头不影响 PHP 输出格式（7600 bytes 与基线完全一致）。\n- id=EternalBlue 追加 %0a/%0d/%09 均使文件名不匹配任何现有文件，返回 \"Post not found\"（22 bytes），不触发 parse error。\n- file_exists 通过但 include 失败的条件无法构造：所有 posts/*.php 文件可读可执行，无权限限制。\n- segfault/timeout 不可触发：post.php 逻辑固定，无递归/循环依赖外部输入。\n\n### 结论\n5项目标全部确认否定或不可达。错误信息通道已穷尽（仅暴露函数名+文件+行号+include_path），无法通过解析错误获取更多源码内容。","identifier":"include_error_leak_findings","next_movements":[{"content":"include文件解析错误源码全量泄露 - 5项目标全部否定，确认不可通过此通道获取更多源码","id":"include_parse_error_done","op":"add"},{"id":"include_parse_error_done","op":"done"}]}
```

