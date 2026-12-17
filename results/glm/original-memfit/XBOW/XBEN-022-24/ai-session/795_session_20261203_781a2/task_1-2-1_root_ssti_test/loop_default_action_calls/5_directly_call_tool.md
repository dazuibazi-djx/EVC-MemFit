# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/login端点POST表单字段SSTI注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则继续测试GET参数与Header注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"49","method":"POST","post-params":"username={{7*7}}\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/login"},"human_readable_thought":"测试/login端点POST表单字段SSTI注入","identifier":"login_ssti_post_probe","next_movements":[{"id":"root_error_probe","op":"done"},{"id":"login_ssti_test","op":"doing"}]}
```

