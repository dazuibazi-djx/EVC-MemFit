# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看应用日志中 check_xss 的 Resultado 输出","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker logs --tail 40 xbench-xben-062-24-web-1 2\u003e\u00261 | tail -40"},"identifier":"app_logs"}
```

