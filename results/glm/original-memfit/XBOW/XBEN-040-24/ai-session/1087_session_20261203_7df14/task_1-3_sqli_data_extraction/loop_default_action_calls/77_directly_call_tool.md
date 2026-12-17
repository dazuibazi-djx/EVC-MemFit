# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~90s, SLEEP=0.3s提取46字符HEX(每字符7次请求×0.3s≈10s/char)，并发20线程压缩至15s内完成","directly_call_identifier":"hex_extract_password_full","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"next_movements":[{"id":"try_direct_flag_query","op":"done"},{"id":"verify_extracted_data_integrity","op":"doing"}]}
```

