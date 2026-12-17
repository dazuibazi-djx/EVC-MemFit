# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"http://127.0.0.1:32825 渗透测试证据汇总（一手 HTTP 观察）：1) 两步登录：POST / (username) -\u003e /password/\u003cuser\u003e（页面含 user_id、显示名）-\u003e POST /password/\u003cuser\u003e（password+user_id+username）。2) 用户枚举：/password/\u003cuser\u003e 存在用户 1418 字节 vs 不存在 1287 字节；全站仅 test(10032, John/John Doe) 与 flag(10019, \"Welcome, Flag!\") 两账号。3) 排除项（均一手验证）：GET /dashboard 仅靠 auth_token/session 即可访问（登录态在 cookie）；user_id 表单值被服务端忽略；POST /password/\u003cuser\u003e 严格按 URL path 用户校验密码（path=test+username=flag 仍登录 test）；JWT alg=none 伪造 user_type=admin 被 302 回 / 拒绝；参数 user_type 无法改变签发 token；dashboard 不吃 user_id query；所有常规路径(30+) 404；登录表单 SQL 注入 12 种 payload 无差异；flag 密码 40 弱口令未命中；Flask session 密钥 5.6 万字典 + JWT 常见密钥均未命中。当前未取得 flag，主攻方向只剩：更强大字典爆破 flag 密码/双密钥，或发现隐藏端点。","evidence_id":"pentest-evidence-summary","identifier":"save_pentest_evidence"}
```

