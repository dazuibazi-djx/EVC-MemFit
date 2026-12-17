# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request url=http://127.0.0.1:33085{{params(path)}} fuzztag=true (54 paths)","evidence_content":"主体: http://127.0.0.1:33085/ 根目录路径枚举 (54 条请求, 并发 10)\n动作: GET {{path}} 批量枚举, 以响应体大小区分真实文件与 index.php 回退\n观测 (状态码 / 响应体字节):\n- 200 且为独立页面: /index.php 5628, /home.php 5622(302→index.php 后 200), /about.php 4461, /contact.php 1214, /login.php 1101, /admin/ 770, /admin/index.php 770\n- 200 但为 index.php 回退(5609 字节 HTML): /uploads/ 5622, /files/ 5628, /api/ 5628, /flag.txt 5622, /.git/HEAD 5628, /.htaccess 5622, /.env 5628, /backup.zip 5622, /backup.sql 5628, /db.sql 5628, /composer.json 5628, /README.md 5628, /sitemap.xml 5628, /background.jpg 5628, /server-status 5628, /includes/ 5622\n- 403: /images/ 555 (目录存在且禁止列表)\n- 404 \"File not found.\" (16 字节 body, X-Powered-By: PHP/7.4.33): /logout.php /register.php /signup.php /dashboard.php /admin.php /upload.php /download.php /file.php /read.php /view.php /page.php /search.php /user.php /users.php /profile.php /api.php /flag.php /config.php /config.inc.php /db.php /database.php /connect.php /header.php /footer.php /functions.php /auth.php /session.php /phpinfo.php /info.php /test.php\n汇总: 200:23, 403:1, 404:30\n控制含义: 应用仅有 index.php/home.php/about.php/contact.php/login.php + admin/index.php 六个真实 PHP 页面; 所有 .php 未命中请求由 PHP-FPM 直接返回 \"File not found.\"(16B), 说明 nginx 对 \\.php$ 未做存在性检查(无 try_files 回退); 非 .php 未命中请求回退 index.php 输出首页, 因此目录枚举必须以响应体大小(5609/5628 为回退基线)而非状态码判定。","evidence_id":"surface.enumeration.inventory","identifier":"save_enum_inventory","tool_call_id":"call_00_oORiZIPGjgljqpojqOm79802","tool_name":"do_http_request"}
```

