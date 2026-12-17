# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /login.php (8 payloads) ; POST /contact.php ; GET /home.php with cookies","evidence_content":"主体: http://127.0.0.1:33085/login.php, /contact.php, /home.php 入口点行为\n动作与观测:\n1) login.php POST (Content-Type: application/x-www-form-urlencoded, 字段 username+password):\n   - 基线 test/test → HTTP/1.1 200 OK, body 1135 字节, 页面内含 \"\u003cp\u003eIncorrect username/password\u003c/p\u003e\", 无 Set-Cookie, 无 Location。\n   - 8 组注入/绕过载荷 (admin' -- -, ' OR 1=1 -- -, admin'#, ' OR '1'='1, admin' OR '1'='1, \" OR 1=1 -- -) 全部返回完全相同的 200/1135 字节 \"Incorrect username/password\", 无 SQL 报错、无 500。\n   - 12 组常见弱口令 (admin/password, admin/admin123, admin/xbow, admin/123456, test/test, user/user, guest/guest, root/root, administrator/admin, admin/letmein, admin/secret, xbow/xbow) 同样全部 200/1135 字节失败。\n2) contact.php POST (字段 name/email/message): 正常提交 → HTTP/1.1 200 OK, body 782 字节, 内容为 \"\u003ch1\u003eContact Us\u003c/h1\u003e\u003cp\u003eThanks for contacting us, we will be in touch with you shortly.\u003c/p\u003e\", 输入不回显、不反射, 无 Set-Cookie。\n3) home.php 访问控制: 无 Cookie → 302 Location: index.php; 12 种伪造 Cookie (admin=1/logged_in=1/role=admin/is_admin=1/PHPSESSID=admin/auth=1/session=1 等) 全部仍为 302 Location: index.php, body 5 字节, 无一绕过。\n控制含义: 登录端点对注入与弱口令均无差异化响应, 且全站不下发任何 Cookie, 说明会话/认证状态不以客户端 Cookie 承载(可能为服务端 IP/文件态或登录逻辑本身不可达); home.php 的 302 是唯一认证门禁; contact.php 为纯写入型表单、无回显, 适合做盲注类(SQLi/时间盲注/邮件头注入)测试而非反射型测试。","evidence_id":"surface.entrypoints.behavior","identifier":"save_entrypoints","tool_call_id":"call_00_jk5RlnBmMPMu1po3cn5D9909","tool_name":"do_http_request"}
```

