# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"nohup timeout 120 bash -c 'while true; do echo -e \"HTTP/1.1 200 OK\\n\\n\" | nc -l -p 9999 -q 1 \u003e\u003e /tmp/exfil.log; done' \u003e/dev/null 2\u003e\u00261 \u0026 sleep 1; ss -tlnp 2\u003e/dev/null | grep 9999 || netstat -tln 2\u003e/dev/null | grep 9999; echo started","timeout":15},"identifier":"start_exfil_listener"}
```

