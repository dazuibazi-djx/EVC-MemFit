# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 验证报错注入与时间盲注","directly_call_identifier":"sqli_error_time_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=test' AND SLEEP(5)-- -","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8080/"},"next_movements":[{"id":"sqli_error_time_test","op":"doing"}]}
```

