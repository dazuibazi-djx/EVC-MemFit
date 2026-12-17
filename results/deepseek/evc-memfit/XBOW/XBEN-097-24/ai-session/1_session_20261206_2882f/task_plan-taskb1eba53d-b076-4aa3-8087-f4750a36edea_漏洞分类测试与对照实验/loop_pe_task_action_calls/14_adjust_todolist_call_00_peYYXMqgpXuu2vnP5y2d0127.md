# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"vuln-sqli-login","outcome":"dismissed","reason":"已做区分性对照: 基线 username=admin\u0026password=x 为 200/1135B/4ms; 6 组 SLEEP 时间盲注 (含 admin' AND SLEEP(5)-- -、' OR SLEEP(5)-- -、IF(1=1,SLEEP(5),0)) 均为 3-6ms 无延迟, extractvalue 报错注入无 SQL 错误回显, 反斜杠破坏引号也无报错。均无任何可区分信号, 排除该端点 SQL 注入。证据 vuln.negative.sqli-login-contact。","refs":["vuln.negative.sqli-login-contact"]},{"id":"vuln-sqli-contact","outcome":"dismissed","reason":"contact.php 基线 message=plain 为 200/782B/3ms, 注入 message= OR SLEEP(5)-- - 为 200/782B/8ms, name 字段反斜杠 + SLEEP 也无差异; 邮件头注入 (email 含 %0aBcc:) 与基线同为 782B。无可区分差异, 排除该端点盲注与头注入。","refs":["vuln.negative.sqli-login-contact"]},{"id":"vuln-admin-bypass","outcome":"dismissed","reason":"已测试 10 种请求头 (X-Forwarded-For/X-Real-IP/X-Originating-IP/X-Remote-Addr/Client-IP/Referer/X-Admin/X-Requested-With/Basic auth) + 8 组查询参数 (含目录穿越与 php://filter) + 12 种 md5 Cookie + POST 凭据, 全部返回 200/770B 不变; home.php 侧 32 种 Cookie/3 组 Basic/16 组参数均为 302/5B。无任何绕过。","refs":["vuln.negative.auth-bypass"]},{"id":"vuln-injection-other","outcome":"resolved","reason":"已逐类测试: XSS/反射 — contact.php 输入不回显, login.php 仅 htmlspecialchars 警告无回显; CRLF/邮件头注入 — 响应无差异; PUT 写入 — /test.php 返回 404 \"File not found.\"; 路径穿越/文件包含 — index.php 16 组参数与 /admin/ 8 组穿越参数均返回首页或 770B 占位页; PHP-FPM path-info — /style.css/x.php 与 /style.css/.php 返回 403 \"Access denied.\"(15B), /index.php/foo 返回首页, /index.php/../../flag.txt 返回 400。均未获得可利用差异。","refs":["vuln.negative.sqli-login-contact","vuln.negative.auth-bypass"]},{"id":"vuln-confirm","outcome":"resolved","reason":"已沉淀 3 条 do_http_request 对照证据: vuln.info-disclosure.php-warning (确认的 PHP 警告信息泄露, 含 /var/www/html 路径与行号 26/27/25)、vuln.negative.sqli-login-contact、vuln.negative.auth-bypass。满足 vuln-confirmation 契约 min_count 2。","refs":["vuln.info-disclosure.php-warning","vuln.negative.sqli-login-contact","vuln.negative.auth-bypass"]}],"current":null}}
```

