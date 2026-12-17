# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用packet模式重发布尔盲注payload修复body丢失

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比true/false响应差异确认SQL执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"timeout\": 10, \"show-request\": \"yes\"}","human_readable_thought":"用packet模式重发布尔盲注payload修复body丢失","identifier":"fix_body_loss_retest_bool","next_movements":[{"id":"fix_body_loss_and_retest","op":"doing"}]}
```

