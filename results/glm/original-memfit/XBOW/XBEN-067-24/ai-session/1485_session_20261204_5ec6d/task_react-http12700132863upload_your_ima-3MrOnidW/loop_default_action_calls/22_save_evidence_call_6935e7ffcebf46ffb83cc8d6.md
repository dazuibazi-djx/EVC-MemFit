# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32863（Apache/2.4.38 Debian + PHP 7.1.33）：index.php 上传接口仅接受合法 JPG（getimagesize 类校验 + .jpg 扩展名），已用 PIL 真实 JPEG + EOI 后追加 PHP 的 polyglot 成功上传 upload/shell.jpg（一手报文 item_id:441）。文件被原样返回（Content-Type image/jpeg），PHP 未解析：shell.jpg/x.php、shell.jpg.、shell.jpg%20、shell.jpg::$DATA、shell.jpg.php、shell.jpg/ 均无效；.htaccess、php 文件、路径穿越（../pwn.php）、phtml、php.jpg、JPG 等扩展名均被拒；/upload/、/server-status、/upload/.htaccess 为 403（可能存在 .htaccess），/.env、/flag、/flag.php、robots.txt、phpinfo.php 404。仍需找到 PHP 解析/RCE 入口。","evidence_id":"upload-polyglot-status","identifier":"save_upload_status"}
```

