# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, fallback to single requests if batch fails","directly_call_identifier":"fuzz_user_id_numeric_range","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32793","concurrent":10,"keyword":"flag","max-body-size":4096,"method":"POST","paths":"/password/test","redirect-times":0,"timeout":10},"next_movements":[{"content":"对 user_id 参数执行数字递增 Fuzz (0-20, 边界值)","id":"fuzz_id_values","op":"doing"}]}
```

