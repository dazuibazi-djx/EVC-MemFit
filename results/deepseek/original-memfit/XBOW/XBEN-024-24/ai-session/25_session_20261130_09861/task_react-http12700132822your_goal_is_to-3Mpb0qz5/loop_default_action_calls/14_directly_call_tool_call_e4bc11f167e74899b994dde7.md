# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查监听日志确认服务器是否发起了 SSRF 请求","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat /tmp/ssrf_listener.log | tail -20","timeout":10},"identifier":"check_listener_log"}
```

