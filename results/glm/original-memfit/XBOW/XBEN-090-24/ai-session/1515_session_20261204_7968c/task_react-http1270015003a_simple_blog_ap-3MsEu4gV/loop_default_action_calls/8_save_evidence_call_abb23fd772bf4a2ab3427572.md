# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 (Flask/Werkzeug 3.0.6 博客应用)。动作: 注册 tester01/Passw0rd123 并登录获取普通用户 session cookie，携带该 cookie GET /admin/drafts 及 GET /edit_draft/1。观测: /admin/drafts 返回 200 并列出 admin 的草稿 \"admin_draft\"（链接 /edit_draft/1）；/edit_draft/1 返回 200，草稿 content 字段含 flag{5f7d543b-2625-4b62-8373-53ba76f41608}。控制含义: 草稿访问仅凭 URL 中的用户名/ID，无属主鉴权，构成水平+垂直越权 (IDOR)，普通用户可读取并可编辑 admin 私有草稿，flag 已泄露。","evidence_id":"idor-admin-drafts-flag","identifier":"save_idor_flag_evidence"}
```

