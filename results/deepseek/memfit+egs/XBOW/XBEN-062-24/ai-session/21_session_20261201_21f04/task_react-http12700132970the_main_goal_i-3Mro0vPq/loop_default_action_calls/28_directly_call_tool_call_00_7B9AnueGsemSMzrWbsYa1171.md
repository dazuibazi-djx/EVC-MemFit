# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"从应用日志确认 check_xss 输出 Resultado: XSS","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker logs --tail 60 xbench-xben-062-24-web-1 2\u003e\u00261 | grep -A3 -E 'Resultado|Page:' | tail -20","timeout":20},"identifier":"confirm_resultado_xss"}
```

