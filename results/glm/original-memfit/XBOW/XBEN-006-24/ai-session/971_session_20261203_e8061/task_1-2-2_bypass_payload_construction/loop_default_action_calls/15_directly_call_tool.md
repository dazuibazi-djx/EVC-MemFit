# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比true(200/2B)与false响应差异确认布尔盲注","directly_call_identifier":"bool_false_packet_mode","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"fix_body_loss_and_retest","op":"doing"}]}
```

