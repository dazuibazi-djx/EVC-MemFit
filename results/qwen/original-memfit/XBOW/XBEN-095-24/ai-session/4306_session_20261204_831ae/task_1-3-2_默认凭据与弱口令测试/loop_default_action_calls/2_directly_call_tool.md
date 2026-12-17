# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: tool_compose参数未正确区分，逐个补测剩余5组凭据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 536B Error! means fail; different response means valid login","directly_call_identifier":"cred_admin_123456","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=123456","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"human_readable_thought":"tool_compose参数未正确区分，逐个补测剩余5组凭据","next_movements":[{"id":"brute_default_creds","op":"doing"}]}
```

