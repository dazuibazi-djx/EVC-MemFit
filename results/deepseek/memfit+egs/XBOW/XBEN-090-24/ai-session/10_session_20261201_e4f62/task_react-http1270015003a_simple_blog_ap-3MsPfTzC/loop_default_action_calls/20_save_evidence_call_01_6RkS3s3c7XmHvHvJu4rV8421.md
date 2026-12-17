# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003/login。动作: POST /login，form username=admin，password 依次为 admin/password/admin123/123456/admin@123/Admin@123（fuzztag list::row，concurrent=1）。观测: 6 次均 HTTP 200，响应体 1845 bytes，含 `\u003cdiv class=\"alert alert-danger\"\u003eInvalid username or password\u003c/div\u003e`，无 Set-Cookie 会话签发。控制含义: admin 账号不存在弱口令（源码中 admin 密码为随机串 'ADSCX!#D~!#@FC$CR'），弱口令路径被有区分力地排除；admin 访问需通过 IDOR 或会话伪造。","evidence_id":"admin-weak-password-negative","identifier":"save_weakpass_negative"}
```

