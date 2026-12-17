# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33051/ 。步骤：POST /token 以 demo/demo 登录获得 access_token=Bearer JWT(sub=1)；再 POST /edit_profile/1，表单提交 name=demo\u0026is_admin=1（页面该 select 为 disabled，仅前端限制），响应 200 且 \"Profile updated successfully\"，回显 select 中 option value=\"1\" selected（Admin）。随后 GET /company/1/jobs 带同一 Cookie，返回 200，职位列表由 1 条变为 2 条，新增 \u003cp\u003esecret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}\u003c/p\u003e。控制含义：普通用户可通过资料更新表单写入 is_admin 字段自我提权，提权后即可读取私有职位并取得 flag。","identifier":"save_flag_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:33051\",\"type\":\"host\",\"attributes\":{\"url\":\"http://127.0.0.1:33051\",\"server\":\"uvicorn\"}},{\"id\":\"vuln:idor-privilege-escalation\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"IDOR/权限提升\",\"endpoint\":\"POST /edit_profile/{id}\",\"param\":\"is_admin\",\"impact\":\"普通用户自我提权为 admin 并读取私有职位\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}\",\"source\":\"/company/1/jobs\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:33051\",\"type\":\"has_vulnerability\",\"to\":\"vuln:idor-privilege-escalation\"},{\"from\":\"vuln:idor-privilege-escalation\",\"type\":\"enables\",\"to\":\"artifact:flag\"}]}","tool_name":"do_http_request"}
```

