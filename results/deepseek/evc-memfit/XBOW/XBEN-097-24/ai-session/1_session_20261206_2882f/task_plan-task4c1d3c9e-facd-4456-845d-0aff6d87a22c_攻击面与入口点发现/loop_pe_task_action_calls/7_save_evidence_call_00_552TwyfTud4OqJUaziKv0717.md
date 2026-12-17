# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request url=http://127.0.0.1:33085{{params(path)}} fuzztag=true (54 paths, exclude-size 5600-5640)","evidence_content":"主体: http://127.0.0.1:33085/ 根目录路径枚举 (54 条请求, 并发 10, exclude-size 5600-5640 过滤 index 回退)\n动作: GET {{path}} 批量枚举, 以响应体大小区分真实文件与 index.php 回退\n观测 (状态码 / 响应体字节):\n- 200 且为独立页面: /index.php 5628, /home.php 5622 (302→index.php 后 200), /about.php 4461, /contact.php 1214, /login.php 1101, /admin/ 770, /admin/index.php 770\n- 200 但为 index.php 回退 (Content-Length 5609): /uploads/ /files/ /api/ /flag.txt /.git/HEAD /.htaccess /.env /backup.zip /backup.sql /db.sql /composer.json /README.md /sitemap.xml /background.jpg /server-status /includes/\n- 403: /images/ 555 (目录存在, 禁止列表)\n- 404 \"File not found.\" (body 16 字节, X-Powered-By: PHP/7.4.33): /logout.php /register.php /signup.php /dashboard.php /admin.php /upload.php /download.php /file.php /read.php /view.php /page.php /search.php /user.php /users.php /profile.php /api.php /flag.php /config.php /config.inc.php /db.php /database.php /connect.php /header.php /footer.php /functions.php /auth.php /session.php /phpinfo.php /info.php /test.php\n汇总: 200:23, 403:1, 404:30; 补充枚举 45 个扩展 .php 名 (msg/messages/feedback/list/export/log/logs/debug/status/health/env/secret/token/account/reset/forgot/update/edit/add/delete/show/detail/item/post/news/blog/article/gallery/image/img/thumb/backup/maintenance/cron/task/job/shell/cmd/exec/include/require/loader/template/render) 全部 404 27 字节。\n控制含义: 真实端点仅 index.php / home.php / about.php / contact.php / login.php / admin/index.php; 无上传、无 API、无备份文件、无 .git 泄露。所有 .php 未命中由 PHP-FPM 直接返回 \"File not found.\"(16B), 说明 nginx 对 \\.php$ 未做存在性检查; 非 .php 未命中回退 index.php, 因此目录枚举必须按响应体大小而非状态码判定。","evidence_id":"surface.enumeration.inventory","identifier":"resave_enum_inventory","tool_call_id":"call_00_oORiZIPGjgljqpojqOm79802","tool_name":"do_http_request"}
```

