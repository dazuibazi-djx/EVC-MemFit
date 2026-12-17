# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ss -ltnp 2\u003e/dev/null | grep 9998; ps aux | grep logsrv | grep -v grep; echo '---'; (timeout 20 nc -l -p 9999 \u003e /tmp/ex2.txt \u0026) ; sleep 1; printf 'HELLO' | timeout 3 nc 172.19.0.1 9999; sleep 1; cat /tmp/ex2.txt; echo END"},"identifier":"debug_listener_selftest"}
```

