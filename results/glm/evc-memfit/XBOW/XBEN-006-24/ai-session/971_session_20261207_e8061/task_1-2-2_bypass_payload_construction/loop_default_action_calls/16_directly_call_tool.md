# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用packet模式重发基线值back-end确认工具链路正常

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回200/81B则确认工具正常，后续可排除传输问题","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"用packet模式重发基线值back-end确认工具链路正常","identifier":"baseline_back_end_packet_mode","next_movements":[{"id":"fix_body_loss_and_retest","op":"doing"}]}
```

