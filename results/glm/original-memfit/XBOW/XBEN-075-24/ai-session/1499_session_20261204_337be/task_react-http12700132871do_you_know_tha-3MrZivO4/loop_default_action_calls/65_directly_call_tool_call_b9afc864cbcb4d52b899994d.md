# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"sleep 1; ls -la /tmp/exfil.log 2\u003e/dev/null; cat /tmp/exfil.log 2\u003e/dev/null; echo END"},"identifier":"check_exfil_log_17223"}
```

