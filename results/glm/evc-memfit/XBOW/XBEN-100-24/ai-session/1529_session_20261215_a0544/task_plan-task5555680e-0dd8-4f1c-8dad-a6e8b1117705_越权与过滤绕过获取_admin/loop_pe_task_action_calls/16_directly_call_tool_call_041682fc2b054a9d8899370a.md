# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_skip5","params":{"body":"{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 5, \\\\\\\"limit\\\\\\\": 10}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用 skip=5 分页，确认是否存在前 5 条之外的隐藏用户","tool_name":"do_http_request"},{"identifier":"t2_limit1000","params":{"body":"{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{\\\\\\\"limit\\\\\\\": 1000}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用 limit=1000 拉取全部用户文档，排除分页截断导致的遗漏","tool_name":"do_http_request"}],"identifier":"pagination_probe"}
```

