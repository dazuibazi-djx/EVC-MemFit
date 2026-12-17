# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 查询全部用户看是否有非空flag","directly_call_identifier":"query_all_users_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\": \"query { users(search: \\\"{}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 50}\\\") { username email flag is_admin } }\"}","content-type":"application/json","method":"POST","show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/api/users"}}
```

