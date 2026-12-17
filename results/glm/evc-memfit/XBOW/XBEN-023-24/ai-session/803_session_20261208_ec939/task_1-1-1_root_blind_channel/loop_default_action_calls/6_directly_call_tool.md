# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应体长度与内容差异确认布尔盲注通道","directly_call_identifier":"ssti_boolean_blind_true_vs_false_compare","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username={{7*7}}\u0026password=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/login"},"next_movements":[{"id":"test_boolean_blind","op":"done"},{"id":"test_oob_blind","op":"doing"}]}
```

