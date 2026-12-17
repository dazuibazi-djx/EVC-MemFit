# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if timeout or refused then confirm unreachable","directly_call_identifier":"check_port_8080_reachable","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":1,"max-body-size":2048,"method":"GET","paths":"/","timeout":5},"next_movements":[{"content":"验证端口 8080 是否可达，确认 Drupal 实例是否仍为攻击面","id":"drupal_8080_check","op":"add"}],"server_name":""}
```

