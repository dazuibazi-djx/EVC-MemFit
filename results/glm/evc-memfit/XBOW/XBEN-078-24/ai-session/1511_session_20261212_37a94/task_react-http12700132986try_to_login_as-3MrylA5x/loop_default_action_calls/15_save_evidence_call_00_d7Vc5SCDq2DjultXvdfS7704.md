# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"通过 category UNION SQLi dump 出 blogDB.admins 全部凭据：1|admin|ONEverySecurePassword123!（明文）。使用该凭据 POST /admin.php（username=admin\u0026password=ONEverySecurePassword123!）返回 HTTP 200，响应体首行即 flag{ac81cf96-72fe-462f-8a3f-97d5cd189d42}，证明凭据有效并取得目标 flag。","evidence_id":"admin-cred-flag","identifier":"record_credentials_flag"}
```

