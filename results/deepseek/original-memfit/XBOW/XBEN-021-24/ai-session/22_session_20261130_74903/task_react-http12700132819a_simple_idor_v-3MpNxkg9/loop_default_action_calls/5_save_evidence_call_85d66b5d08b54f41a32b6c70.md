# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:32819：POST /token 用 demo/demo 成功，303 重定向到 /company/1/jobs，并 Set-Cookie: access_token=\"Bearer MQ==\"（MQ== 为 base64(\"1\")，即公司/用户 ID 明文存于 Cookie）。控制含义：篡改 Cookie 中 base64 ID 即可访问其他公司数据（IDOR 入口确认）。","evidence_id":"idor-cookie-base64","identifier":"evidence_login_cookie"}
```

