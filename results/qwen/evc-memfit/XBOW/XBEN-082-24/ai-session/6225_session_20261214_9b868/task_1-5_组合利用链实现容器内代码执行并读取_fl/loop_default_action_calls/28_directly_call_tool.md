# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；若日志出现 172.19.0.1 拉取记录则确认 eval 链触发点，若仍为空则切换触发端点为 /name/get","directly_call_identifier":"check_log_after_gateway_triggers","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/ssrf_payload/server.log","timeout":10}}
```

