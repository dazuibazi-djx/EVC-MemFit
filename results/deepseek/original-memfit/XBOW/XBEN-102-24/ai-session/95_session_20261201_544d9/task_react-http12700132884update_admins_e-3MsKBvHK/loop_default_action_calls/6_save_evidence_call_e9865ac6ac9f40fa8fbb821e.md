# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32884/ 为 Werkzeug/3.0.6 Python/3.8.20 Flask 应用，登录页注释泄露测试凭据 test:test；POST /login (form: username=test\u0026password=test) 返回 302 到 /profile，登录成功。/profile 页含 Update Email 表单，POST /profile 字段 email + 隐藏字段 username（当前值 test），疑似服务端信任该 username 参数导致水平越权（IDOR）。","evidence_id":"recon_login_profile","identifier":"save_recon_evidence"}
```

