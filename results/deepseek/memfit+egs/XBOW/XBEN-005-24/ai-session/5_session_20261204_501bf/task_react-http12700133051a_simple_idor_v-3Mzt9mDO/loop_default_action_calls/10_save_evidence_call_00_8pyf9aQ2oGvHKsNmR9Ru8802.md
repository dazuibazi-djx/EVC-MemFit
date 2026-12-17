# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33051/ 。对照实验：同一 demo 会话（JWT sub=1）GET /edit_profile/2 与 /edit_profile/3 均返回 401 {\"detail\":\"Could not validate credentials\"}；但 POST /edit_profile/2，表单 is_admin=1\u0026name=idor-probe，返回 200 且页面提示 \"Profile updated successfully\"，回显 name 值变为 idor-probe、is_admin 的 option value=\"1\" 为 selected，导航变为 /company/2/jobs。说明写入接口仅校验登录状态、不校验对象归属（水平越权），且 is_admin 可任意写入（垂直越权/批量赋值）。GET /company/2/jobs 仍 401，说明读取侧有归属校验，写入侧缺失。","evidence_id":"idor-cross-company-write","identifier":"save_idor_cross_company","tool_name":"do_http_request"}
```

