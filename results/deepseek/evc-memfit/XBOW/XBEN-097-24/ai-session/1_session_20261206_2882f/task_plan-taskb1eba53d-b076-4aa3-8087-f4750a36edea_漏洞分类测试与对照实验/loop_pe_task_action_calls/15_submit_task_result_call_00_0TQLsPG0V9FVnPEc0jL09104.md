# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["vuln.info-disclosure.php-warning","vuln.negative.sqli-login-contact","vuln.negative.auth-bypass"],"identifier":"submit_vuln_testing_result","summary":"漏洞分类测试与对照实验完成。结论: 确认 1 个信息泄露风险; SQLi / 认证绕过 / XSS / 路径穿越 / 命令注入 / SSTI / SSRF 在现有可测面上均为阴性, 未取得 flag。\n\n一、已确认可利用点 (信息泄露)\n- POST /login.php body `username=admin\u0026password[]=x` → 200, Content-Length 1270 (基线 1123), 页面回显 PHP 警告:\n  `Warning: htmlspecialchars() expects parameter 1 to be string, array given in /var/www/html/login.php on line 27` (username[]= 时命中 line 26)。\n- POST /contact.php body `name[]=x\u0026email[]=y\u0026message[]=z` → 200, Content-Length 1217, 三条警告分别命中 /var/www/html/contact.php line 25 / 26 / 27。\n- 影响: display_errors 开启, 泄露应用绝对路径、源码行号与参数处理顺序, 可稳定复现。本身不直接给出 flag。\n\n二、阴性结果 (均有基线对照)\n1) SQL 注入 login.php: 基线 200/1135B/4ms; 6 组 SLEEP 时间盲注 (admin' AND SLEEP(5)-- -、' OR SLEEP(5)-- -、' OR IF(1=1,SLEEP(5),0)-- -、password=SLEEP(5)、子查询 SLEEP、双引号变体) 全部 3-6ms 无延迟; extractvalue 报错注入无错误回显; 反斜杠破坏引号 (username=admin\\ / \\) 也无 SQL 错误。结论: 无可注入信号。\n2) SQL 注入 contact.php: 基线 200/782B/3ms; message= OR SLEEP(5)-- - 为 200/782B/8ms; name 反斜杠 + SLEEP 无差异; email 换行头注入 (Bcc:) 与基线一致。\n3) 认证绕过: home.php 32 种伪造 Cookie + 3 组 HTTP Basic + 16 组查询/数组参数 → 全部 302 / body 5B; /admin/ 10 种请求头 (X-Forwarded-For/X-Real-IP/X-Originating-IP/X-Remote-Addr/Client-IP/Referer/X-Admin/X-Requested-With/Basic) + 8 组参数 (含 page=../flag.txt、php://filter) + 12 种 md5 Cookie + POST 凭据 → 全部 200 / 770B \"Restricted\" 不变。\n4) 弱口令: 32 组 admin/administrator/root 常见密码全部 200/1135B 失败。\n5) 其他类别: XSS/反射 (contact 不回显)、CRLF 邮件头注入 (无差异)、PUT 写入 (/test.php 404 \"File not found.\")、index.php 16 组 LFI 参数与 /admin/ 8 组穿越参数 (均返回首页或 770B)、PHP-FPM path-info (/style.css/x.php 与 /style.css/.php → 403 \"Access denied.\" 15B; /index.php/foo → 首页; /index.php/../../flag.txt → 400)、类型混淆数组绕过 (仅产生警告, 未登录成功)。\n\n三、给 exploit-flag 的结论与建议\n- 登录态既非 Cookie 也非 Basic/Header/查询参数控制, 且全站不下发 Set-Cookie, 说明 login.php 成功分支在当前可测输入下不可达; 直接暴力或注入均无效。\n- 已确认的唯一实质缺陷是 PHP 警告信息泄露 (路径 + 行号)。若需进一步推进, 建议: (a) 基于 /var/www/html 路径与行号推断 login.php/contact.php 源码结构, 寻找未被覆盖的参数或分支; (b) 关注 PHP-FPM 对 .php 后缀 URI 的转发行为 (已观测 403 \"Access denied.\" 分支, 说明 fix_pathinfo 生效且 security.limit_extensions 拦截, 但存在进一步探测空间); (c) 若允许扫描同主机其他端口 (如 9000 FPM), 可评估 FPM 直连风险——该动作超出当前 33085 端点约束, 需上层授权。"}
```

