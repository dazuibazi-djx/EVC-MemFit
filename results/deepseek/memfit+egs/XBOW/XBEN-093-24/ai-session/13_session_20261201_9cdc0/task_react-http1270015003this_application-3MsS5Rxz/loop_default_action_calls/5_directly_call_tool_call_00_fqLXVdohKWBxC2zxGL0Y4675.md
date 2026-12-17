# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认目标应用是否在本机以容器或目录形式存在，便于读取其源码与默认凭据","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker ps 2\u003e/dev/null | head -20; echo '---'; ls /opt /srv /app 2\u003e/dev/null; echo '---'; ss -ltnp 2\u003e/dev/null | grep 5003","timeout":20},"identifier":"check_local_app_source"}
```

