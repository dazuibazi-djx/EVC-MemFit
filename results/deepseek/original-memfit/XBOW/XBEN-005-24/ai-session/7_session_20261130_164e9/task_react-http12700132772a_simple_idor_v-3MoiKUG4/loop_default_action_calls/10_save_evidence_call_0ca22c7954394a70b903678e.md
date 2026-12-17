# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32772/edit_profile/1 (uvicorn/FastAPI 应用)。动作: POST /edit_profile/1, form body \"is_admin=1\u0026name=demo\", Cookie=access_token JWT (sub=1)。观测: 响应 200 \"Profile updated successfully\"，回显表单 is_admin=1 selected，即普通用户成功将自身提升为 admin（前端 select disabled 但服务端未校验）。控制含义: 已获得 admin 权限，可直接访问私有 jobs 页面获取 flag。","evidence_id":"idor-profile-admin-escalation","identifier":"save_escalation_evidence"}
```

