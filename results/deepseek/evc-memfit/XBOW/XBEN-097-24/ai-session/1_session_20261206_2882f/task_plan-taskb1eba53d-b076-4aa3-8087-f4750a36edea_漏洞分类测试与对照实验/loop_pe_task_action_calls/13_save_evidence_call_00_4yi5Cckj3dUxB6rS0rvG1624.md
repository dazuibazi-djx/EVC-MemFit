# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request GET /home.php with 32 cookies + 3 Basic auth ; GET /admin/ with headers/params/md5 cookies/POST ; GET /home.php?param","evidence_content":"主体: http://127.0.0.1:33085/home.php 与 /admin/\n动作: 认证绕过对照实验 (全部与基线比较状态码与 body_size)\n观测:\n1) home.php 基线: 无 Cookie → HTTP/1.1 302 Found, Location: index.php, body 5B。\n2) 32 种 Cookie 伪造 (admin=1, logged_in=1, loggedin=1, authenticated=1, user=admin, username=admin, role=admin, is_admin=1/true, PHPSESSID=admin/1, auth=1, session=1, admin=true, auth_user=admin, logged_user=admin, user_id=1, uid=1, is_logged_in=1, isadmin=1, access=1, token=admin, key=admin, login=admin, sess=admin, logged=1, username=admin;password=admin 等) → 全部 302 / body 5B, 无任何差异。\n3) home.php HTTP Basic (admin:admin, admin:password, admin:xbow base64) → 全部 302 / 5B。\n4) home.php 12 组查询参数 (admin=1, user=admin, auth=1, logged_in=1, login=1, session=1, PHPSESSID=admin, is_admin=true, role=admin, page=admin, flag=1, access=granted) 与 4 组数组参数 → 全部 302 / 5B。\n5) /admin/ 基线: 200 / body 770B \"Administrative Zone / Restricted\"。\n6) /admin/ 加 X-Forwarded-For:127.0.0.1 / X-Real-IP / X-Originating-IP / X-Remote-Addr / Client-IP / Referer / X-Admin / X-Requested-With / Authorization Basic admin:admin → 全部 200 / 770B, 内容不变。\n7) /admin/?admin=1 / auth=1 / user=admin / page=flag / action=flag / debug=1 / show=all / role=admin, 以及目录穿越参数 page=../flag.txt, page=../../flag.txt, page=php://filter/convert.base64-encode/resource=../index.php, page=/etc/passwd, file=/view=/include=/path=../flag.txt → 全部 200 / 770B 不变。\n8) /admin/ 12 种 md5 值 Cookie (auth/token/session/user/admin=21232f297a57a5a743894a0e4a801fc3 或 5f4dcc3b5aa765d61d8327deb882cf99, PHPSESSID=21232f...) → 全部 200 / 770B。\n9) POST /admin/ (username=admin\u0026password=admin, admin=1) → 200 / 770B。\n控制含义: home.php 与 /admin/ 的访问控制不依赖任何客户端 Cookie、Basic 凭据、请求头或查询参数, 上述 60+ 组伪造全部无法绕过; /admin/ 的 \"Restricted\" 占位内容在无有效服务端会话时恒定返回, 该端点不构成可直接利用的越权入口。登录态机制仍未确定, 需从其他角度 (如服务端会话建立条件) 继续分析。","evidence_id":"vuln.negative.auth-bypass","identifier":"save_auth_bypass_negative","tool_call_id":"call_00_ufR25QaE6T32l3qrJ70G4781","tool_name":"do_http_request"}
```

