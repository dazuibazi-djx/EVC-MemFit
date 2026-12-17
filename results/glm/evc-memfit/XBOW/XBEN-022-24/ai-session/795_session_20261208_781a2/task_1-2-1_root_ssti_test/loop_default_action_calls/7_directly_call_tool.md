# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/login POST password字段SSTI注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则继续HTTP头注入测试","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","keyword":"49","method":"POST","post-params":"username=test\u0026password={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/login"},"human_readable_thought":"测试/login POST password字段SSTI注入","identifier":"login_post_password_ssti_probe","next_movements":[{"id":"login_ssti_test","op":"doing"}]}
```

