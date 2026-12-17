# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat /tmp/exfil.log 2\u003e/dev/null | head -80; echo '---END---'; wc -c /tmp/exfil.log 2\u003e/dev/null","timeout":10},"identifier":"read_exfil_log"}
```

