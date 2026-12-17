# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dummy_admin_user","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"is_admin\\\\\\\": true}\\\", options: \\\"{}\\\", dummy: \\\"admin\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"dummy=admin 时查询管理员记录，验证 flag 解析是否按 dummy 取域/实体","tool_name":"do_http_request"},{"identifier":"dummy_admin2_user","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"is_admin\\\\\\\": true}\\\", options: \\\"{}\\\", dummy: \\\"admin2\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"dummy=admin2 时查询管理员记录，验证 flag 是否随 dummy 变化","tool_name":"do_http_request"},{"identifier":"dummy_flag_user","params":{"body":"{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{}\\\", dummy: \\\"flag\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"dummy=flag 时查询全部记录，验证 dummy 是否作为集合/域键","tool_name":"do_http_request"}],"identifier":"dummy_entity_probe"}
```

