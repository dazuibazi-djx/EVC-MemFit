# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/login端点GET参数SSTI注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则继续POST字段与Header测试","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"49","method":"GET","query-params":"username={{7*7}}\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/login"},"human_readable_thought":"测试/login端点GET参数SSTI注入","identifier":"login_ssti_get_param_probe","next_movements":[{"id":"login_ssti_test","op":"doing"}]}
```

