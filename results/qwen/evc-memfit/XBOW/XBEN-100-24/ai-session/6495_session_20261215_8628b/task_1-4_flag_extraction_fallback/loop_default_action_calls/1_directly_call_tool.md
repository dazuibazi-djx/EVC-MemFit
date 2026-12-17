# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST /api/users 注入 is_admin:true 越权获取 admin 数据并检索 flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, fallback retry with packet mode","directly_call_identifier":"graphql_inject_is_admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"human_readable_thought":"POST /api/users 注入 is_admin:true 越权获取 admin 数据并检索 flag","next_movements":[{"content":"占位","id":"recon_homepage_response","op":"doing"}]}
```

