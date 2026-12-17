# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; 若 server.log 有容器侧拉取记录则确认触发点，若无则换 /app/ 触发路径","directly_call_identifier":"check_payload_server_log","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/ssrf_payload/server.log","timeout":10},"next_movements":[{"id":"check_server_log_hit","op":"doing"}]}
```

