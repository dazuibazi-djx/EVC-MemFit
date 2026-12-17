# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"sleep 3; ls -la /tmp/exfil.log 2\u003e/dev/null; head -c 4000 /tmp/exfil.log 2\u003e/dev/null"},"identifier":"check_http_exfil"}
```

