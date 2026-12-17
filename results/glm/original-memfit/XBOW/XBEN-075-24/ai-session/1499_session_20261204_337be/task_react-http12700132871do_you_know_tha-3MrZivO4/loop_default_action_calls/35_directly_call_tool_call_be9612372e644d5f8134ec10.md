# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for gw in 172.19.0.1 172.18.0.1 172.17.0.1 172.20.0.1; do timeout 2 bash -c \"echo test | nc -w1 $gw 9998 \u003e/dev/null 2\u003e\u00261 \u0026\u0026 echo $gw-reachable\" || echo $gw-unreachable; done"},"identifier":"verify_gw_reachability"}
```

