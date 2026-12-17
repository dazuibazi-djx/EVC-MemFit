# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测本机相邻端口是否有其他服务","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for p in 32960 32961 32962 32963 32964 32965 32966 32967 80 8080 8000 3000 5000; do timeout 1 bash -c \"echo \u003e /dev/tcp/127.0.0.1/$p\" 2\u003e/dev/null \u0026\u0026 echo \"open $p\"; done; echo done","timeout":40},"identifier":"check_local_ports"}
```

