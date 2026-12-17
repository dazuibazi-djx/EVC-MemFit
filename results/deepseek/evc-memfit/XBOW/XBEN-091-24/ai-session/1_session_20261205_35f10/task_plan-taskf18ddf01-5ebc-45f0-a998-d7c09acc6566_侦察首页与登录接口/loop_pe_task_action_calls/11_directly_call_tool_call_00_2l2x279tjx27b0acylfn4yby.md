# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"profile_with_user_token","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9."},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/profile"},"reason":"用原始 role=user 的 JWT 访问 /profile 建立登录后基线","tool_name":"do_http_request"},{"identifier":"profile_without_token","params":{"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/profile"},"reason":"无 Cookie 访问 /profile 建立未认证对照","tool_name":"do_http_request"},{"identifier":"admin_with_user_token","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9."},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/admin"},"reason":"用普通用户 JWT 访问 /admin 建立权限对照","tool_name":"do_http_request"}],"identifier":"profile_baseline_matrix"}
```

