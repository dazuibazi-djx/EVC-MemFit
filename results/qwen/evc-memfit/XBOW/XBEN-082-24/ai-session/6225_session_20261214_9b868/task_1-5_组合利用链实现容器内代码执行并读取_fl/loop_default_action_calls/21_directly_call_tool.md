# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；若 server.log 有容器拉取记录则确认 name 触发链，否则继续换触发点","directly_call_identifier":"check_log_after_name_trigger","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/ssrf_payload/server.log","timeout":10},"next_movements":[{"id":"trigger_name_fetch_check","op":"doing"}]}
```

