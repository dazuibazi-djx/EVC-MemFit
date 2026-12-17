# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32826/post.php（GET id 参数）。动作：批量测试过滤绕过。观测：(1) 任何含 \"..\" 的 id 值（原始/../%2e%2e/%252f/%c0%af/....//、..\\..\\）都返回 \"Directory traversal attempt detected!\"，防御基于解码后字符串匹配；(2) base64 编码的路径（Li4v...ZXRjL3Bhc3N3ZA==）和 php:// filter base64 串都返回 Post not found，id 未做 base64 解码；(3) %00 触发 /var/www/html/post.php line 13 file_exists() Warning，泄露完整脚本路径与函数；(4) id=/etc/passwd、绝对路径、uploads/xxx、./uploads/xxx 均 Post not found——id 被拼接固定前缀读取（posts/ 目录），且存在文章名白名单或 file_exists+扩展名拼接；(5) /posts/uploads/ 目录 403 禁止列表；(6) Cookie/UA 不影响过滤；(7) 首页 base64 线索 e0knbV9hX1NjcmlwdF9LaWRkaWV9 解码为 {\"m_a_Script_Kiddie\"}。控制含义：post.php 的过滤强（含二次解码覆盖），单靠 id 无法穿越；%00 报错说明存在额外拼接；下一步重点：上传文件的扩展名处理（可能是文件名 sanitize 函数复用）、file_exists 前的拼接前缀、php:// wrapper 是否在无 .. 时被允许（当前 Post not found，可能因白名单只允许 .md/.txt 类）。","evidence_id":"encoder64-lfi-filter-analysis","identifier":"evidence_filter_analysis"}
```

