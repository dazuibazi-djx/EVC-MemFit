# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~90s, SLEEP=0.2s串行提取46字符HEX，每字符约1.5s，总计约70s完成","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"identifier":"serial_hex_extract_password","next_movements":[{"id":"serial_hex_extract_password","op":"doing"},{"id":"verify_extracted_data_integrity","op":"done"}]}
```

