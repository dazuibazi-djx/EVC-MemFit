# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测根路径5个常见参数的CANARY_ROOT反射

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to single do_http_request per param if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32806","concurrent":5,"keyword":"CANARY_ROOT","max-body-size":4096,"method":"GET","timeout":10},"human_readable_thought":"批量探测根路径5个常见参数的CANARY_ROOT反射","identifier":"root_canary_batch_params","next_movements":[{"id":"root_canary_single_req","op":"doing"}]}
```

