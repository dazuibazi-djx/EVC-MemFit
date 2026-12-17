# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32826/posts/upload-article.php（Encoder64 Blog，Apache/2.4.54 + PHP 7.4.33）。动作：POST multipart 上传 name/email/articleFile，filename=shell.php，内容 \u003c?php echo \"SHELL_OK_\".php_uname(); ?\u003e。观测：服务器返回\"Thank you for submitting\"，文件落盘于 /posts/uploads/shell.php；GET 该路径返回 200，Content-Type: text/x-php，PHP 代码未被执行（原文回显）。同时确认上传 .txt 文件（article.txt/pwn.txt）可经 /posts/uploads/\u003cfilename\u003e 直接访问，文件名中的 ../ 被清洗（../../PWNPATH_3K1.txt 未在上级目录出现）。控制含义：存在任意文件上传但 uploads 目录不执行 PHP；LFI 入口 post.php?id= 存在\"Directory traversal attempt detected!\"过滤（任何含 .. 的输入，含双重编码均拦截），%00 可触发 /var/www/html/post.php line 13 file_exists() 报错泄露路径。后续方向：post.php?id= 可能对上传目录白名单（posts/uploads/pwn 或 uploads/pwn 均返回 Post not found，尚未测 uploads/ 内相对路径拼接形式）。","evidence_id":"encoder64-upload-php-notexecuted","identifier":"evidence_upload_php"}
```

