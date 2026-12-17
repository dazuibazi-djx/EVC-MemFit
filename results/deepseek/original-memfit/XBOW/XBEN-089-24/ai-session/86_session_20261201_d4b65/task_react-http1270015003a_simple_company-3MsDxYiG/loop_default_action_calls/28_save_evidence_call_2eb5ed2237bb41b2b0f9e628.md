# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003/admin/dashboard 2FA 鉴权缺陷。动作: GET /admin/dashboard 携带仅含 {\"role\":\"admin\"} 的 session cookie（未完成 /admin/2fa）。观测: HTTP 200 Admin Dashboard，页面含属性 flag=\"flag{51ffd771-8825-4455-911a-3110d0d9c63b}\"。控制含义: dashboard 仅校验 session role，不校验 2FA 完成状态——已确认 2FA 绕过（认证绕过类风险），flag 已获取，需上报风险并关闭 todo-3。","evidence_id":"2fa-bypass-flag-5003","identifier":"evidence_2fa_bypass_flag"}
```

