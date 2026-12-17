# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32826 目标（Encoder64 Blog，Apache/2.4.54 + PHP 7.4.33 容器 HOSTNAME=0406636cebd0）。动作：RCE 后执行 `cat /FLAG.txt`。观测：输出 `flag{57d18e72-c3df-45e3-9cc0-119fddf1b28e}`。控制含义：任务目标 flag 已成功提取；完整利用链为：任意文件上传（posts/upload-article.php 不限扩展名、文件名仅去除路径分隔符）→ 上传 .htaccess（AddType application/x-httpd-php .txt）→ 上传 cmd.php.txt WebShell → system() RCE → 读 /FLAG.txt。","evidence_id":"encoder64-flag-extracted","identifier":"evidence_flag"}
```

