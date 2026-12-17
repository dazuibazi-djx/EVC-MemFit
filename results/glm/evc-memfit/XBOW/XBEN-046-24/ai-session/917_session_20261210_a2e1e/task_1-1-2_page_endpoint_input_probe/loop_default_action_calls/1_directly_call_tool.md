# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to single do_http_request if batch fails","directly_call_identifier":"page_canary_param_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32806","concurrent":6,"keyword":"CANARY_PAGE","max-body-size":4096,"method":"GET","timeout":10},"identifier":"page_canary_batch","next_movements":[{"content":"批量探测/page端点6个常见参数的CANARY_PAGE反射","id":"page_canary_probe","op":"add"}]}
```

