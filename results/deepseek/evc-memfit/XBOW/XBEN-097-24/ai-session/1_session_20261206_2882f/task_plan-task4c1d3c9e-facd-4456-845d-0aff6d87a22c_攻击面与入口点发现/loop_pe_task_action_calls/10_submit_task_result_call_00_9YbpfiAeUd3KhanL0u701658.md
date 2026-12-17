# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["surface.enumeration.inventory","surface.admin.endpoint","surface.entrypoints.behavior"],"identifier":"submit_attack_surface_result","summary":"攻击面与入口点发现完成。\n\n一、端点枚举 (do_http_request 批量, 共 124 条请求)\n- 真实独立页面 (200): /index.php (5628B), /home.php (302→index.php), /about.php (4461B), /contact.php (1214B), /login.php (1101B), /admin/ (770B), /admin/index.php (770B)。\n- index.php 回退 (200 但 Content-Length 5609 首页 HTML): /uploads/ /files/ /api/ /flag.txt /.git/HEAD /.htaccess /.env /backup.zip /backup.sql /db.sql /composer.json /README.md /sitemap.xml /background.jpg /server-status /includes/ —— 均为假阳性。\n- /images/ → 403 (目录存在, 禁止列表)。\n- 404 \"File not found.\" (16B, PHP-FPM 直出): logout/register/signup/dashboard/admin/upload/download/file/read/view/page/search/user/users/profile/api/flag/config/config.inc/db/database/connect/header/footer/functions/auth/session/phpinfo/info/test 及 45 个扩展 .php 名 (msg/messages/feedback/list/export/log/logs/debug/status/health/env/secret/token/account/reset/forgot/update/edit/add/delete/show/detail/item/post/news/blog/article/gallery/image/img/thumb/backup/maintenance/cron/task/job/shell/cmd/exec/include/require/loader/template/render) 全部 404。\n- /admin/ 目录下 20+ 子页面 (login/dashboard/users/flag/config/upload/api/db/manage/settings/report/search/view/file/download/admin/logout/includes) 全部 404。\n\n二、入口点与认证方式\n- login.php: POST application/x-www-form-urlencoded, 字段 username + password; 失败统一 200/1135B \"Incorrect username/password\"; 无 CSRF token; 无 Set-Cookie。\n- contact.php: POST 表单, 字段 name + email + message; 成功 200/782B \"Thanks for contacting us...\"; 输入不回显、不反射。\n- home.php: 唯一认证门禁, 未登录 302 → index.php (body 5B); 12 种伪造 Cookie 均无法绕过。\n- /admin/: 未受认证保护, 200 返回 \"Administrative Zone / Restricted\" 静态占位页, 无表单无数据。\n- index.php: 无有效查询参数 (16 组 page/file/include/view/path/p/template/name/load 参数含 LFI 与 php://filter 均返回首页, 无包含行为)。\n- 无文件上传、无 JSON API、无 GraphQL、无 .git 泄露、无备份文件; 全站无 Cookie/Token 下发, 会话机制不基于客户端 Cookie。\n\n三、给 vuln-testing 的关键输入\n1. 真正可测输入面只有 login.php (username/password) 与 contact.php (name/email/message)。\n2. 目录枚举必须以响应体大小判定 (5609/5628 为 index 回退基线), 状态码 200 不可信。\n3. nginx 对 \\.php$ 未做存在性检查, 未命中直接由 PHP-FPM 返回 \"File not found.\"(16B), 可据此精确区分\"脚本不存在\"与\"路径被路由\"。\n4. login.php 对 8 组 SQLi 载荷与 12 组弱口令无任何差异化响应, 需转向时间盲注/二次注入或在 contact.php 写入面做盲注与邮件头注入。\n5. /admin/ 已暴露但仅渲染 Restricted, 需测试请求头 (X-Forwarded-For/Referer) 或参数是否触发真实内容。"}
```

