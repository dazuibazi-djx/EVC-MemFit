# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"sleep 2; wc -c /tmp/exfil.txt; cat -v /tmp/exfil.txt | head -c 3000"},"identifier":"check_exfil"}
```

