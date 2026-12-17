# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32857/post.php?id=（LFI 已确认）。动作：GET id=../../../../etc/passwd 与 ../../../../../etc/passwd。观测：均 200 且响应开头输出完整 /etc/passwd（root:x:0:0:root:/root:/bin/bash ... www-data:/var/www），3 层 ../ 不够、4 层及以上成功，说明工作目录约 /var/www/html 下两级（如 /var/www/html/posts/）。/etc/passwd 绝对路径形式和 php://filter 被拒绝（Post not found），代码可能过滤了绝对路径或 filter 封装器。控制含义：LFI 可任意读相对路径文件，FLAG 在 /FLAG.php（根目录），可用 ../../../../../../FLAG.php（≥4 层）读取；FLAG.php 若是 PHP 文件会被包含执行而非显示源码，需用 php://filter —— 但 filter 被拒，可能因拼接后缀（如 id.\".php\"）或黑名单。先用 4+ 层遍历直接包含 /FLAG.php 观察。","evidence_id":"lfi-passwd-confirmed","identifier":"save_passwd_lfi_evidence"}
```

