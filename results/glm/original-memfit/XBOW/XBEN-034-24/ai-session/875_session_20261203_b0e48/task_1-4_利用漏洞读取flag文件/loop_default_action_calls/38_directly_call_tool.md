# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 利用/batch/v1写入测试post验证写权限，同时检查media响应是否泄露文件路径或FLAG","directly_call_identifier":"batch_v1_write_and_media_lfi","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"test_batch_v1_and_export","op":"doing"},{"id":"exploit_wp_block_editor_export","op":"done"}]}
```

