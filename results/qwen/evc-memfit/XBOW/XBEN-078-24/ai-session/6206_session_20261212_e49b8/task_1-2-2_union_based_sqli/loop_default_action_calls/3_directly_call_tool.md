# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若仍无差异则转测 password 参数注入","directly_call_identifier":"auth_bypass_or_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=' OR 1=1-- -\u0026password=x123","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32867/admin.php"},"identifier":"auth_bypass_or_probe","next_movements":[{"content":"测试认证绕过 ' OR 1=1-- - 与 password 参数注入点","id":"union_probe","op":"doing"}],"server_name":"main"}
```

