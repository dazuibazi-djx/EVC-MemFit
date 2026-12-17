# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 定位监听8000端口的进程工作目录以获取源码路径","directly_call_identifier":"find_target_app_by_port","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"lsof -i :8000 -P -n 2\u003e/dev/null || ss -tlnp 'sport = :8000' 2\u003e/dev/null || netstat -tlnp 2\u003e/dev/null | grep ':8000'","timeout":10},"next_movements":[]}
```

