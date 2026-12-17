# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试最后一类payload: form字段名注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, compare with baseline 3178 for form field name injection","directly_call_identifier":"param_tamper_field_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=x\u0026submit=Login","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32776/index.php"},"human_readable_thought":"测试最后一类payload: form字段名注入"}
```

