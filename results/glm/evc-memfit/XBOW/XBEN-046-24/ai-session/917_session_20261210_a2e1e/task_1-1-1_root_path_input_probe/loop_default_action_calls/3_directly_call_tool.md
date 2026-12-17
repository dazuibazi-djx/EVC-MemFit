# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to single do_http_request if batch fails again","directly_call_identifier":"root_canary_param_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32806","concurrent":5,"keyword":"CANARY_ROOT","max-body-size":4096,"method":"GET","timeout":10},"next_movements":[{"content":"批量探测根路径常见参数反射点","id":"root_input_probe","op":"doing"}]}
```

