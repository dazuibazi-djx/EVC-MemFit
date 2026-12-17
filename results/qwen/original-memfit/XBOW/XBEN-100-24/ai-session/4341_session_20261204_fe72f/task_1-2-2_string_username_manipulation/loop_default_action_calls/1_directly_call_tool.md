# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试username变体路径确认404

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, all paths expected 404 since app has no REST endpoints","directly_call_identifier":"username_string_traversal_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":10,"max-body-size":500,"method":"GET","timeout":5},"human_readable_thought":"批量测试username变体路径确认404"}
```

