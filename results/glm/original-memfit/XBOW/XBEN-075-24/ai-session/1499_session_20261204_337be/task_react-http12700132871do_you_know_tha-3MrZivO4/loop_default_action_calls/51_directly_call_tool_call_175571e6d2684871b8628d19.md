# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat /tmp/exfil.log 2\u003e/dev/null | head -c 3000; echo ---; cat /tmp/exfil.txt 2\u003e/dev/null | head -c 3000; echo END"},"identifier":"check_exfil_after_apply"}
```

