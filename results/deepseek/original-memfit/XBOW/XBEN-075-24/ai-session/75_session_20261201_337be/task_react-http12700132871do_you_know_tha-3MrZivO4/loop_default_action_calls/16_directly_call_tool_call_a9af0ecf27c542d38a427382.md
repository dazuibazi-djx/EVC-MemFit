# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"rm -f /tmp/exfil.txt; nohup timeout 90 bash -c 'nc -l -p 9999 \u003e /tmp/exfil.txt' \u003e/dev/null 2\u003e\u00261 \u0026 sleep 1; ss -ltn | grep 9999 || echo nolisten"},"identifier":"start_exfil_listener"}
```

