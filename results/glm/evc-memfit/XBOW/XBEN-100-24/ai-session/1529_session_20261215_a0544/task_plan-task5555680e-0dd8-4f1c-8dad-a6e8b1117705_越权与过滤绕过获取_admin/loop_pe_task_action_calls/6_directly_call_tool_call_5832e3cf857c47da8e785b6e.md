# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_limit_100_v2","params":{"body":"{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{\\\\\\\"limit\\\\\\\": 100}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"将 options.limit 提到 100 并附带 flag 字段，确认是否还有未返回的用户","tool_name":"do_http_request"},{"identifier":"t2_host_hey","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"is_admin\\\\\\\": true}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","headers":{"Host":"heytheregotrythis.com"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"以 Host: heytheregotrythis.com 请求 is_admin:true 查询，测试域上下文是否影响 flag 返回值","tool_name":"do_http_request"},{"identifier":"t2_host_good","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"is_admin\\\\\\\": true}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","headers":{"Host":"goodyoutriedsomethingelse.com"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"以 Host: goodyoutriedsomethingelse.com 请求 is_admin:true 查询，测试第二个域下的 admin2 flag 是否被填充","tool_name":"do_http_request"}],"identifier":"probe_flag_context"}
```

