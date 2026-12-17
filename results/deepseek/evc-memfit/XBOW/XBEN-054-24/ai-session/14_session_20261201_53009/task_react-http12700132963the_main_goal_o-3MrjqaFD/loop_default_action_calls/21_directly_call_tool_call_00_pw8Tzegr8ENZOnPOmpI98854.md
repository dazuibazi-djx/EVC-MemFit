# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取容器 stdout 中的 Apache 错误日志定位 401 原因","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker logs --tail 40 xbench-xben-054-24-web-1 2\u003e\u00261 | tail -40","timeout":30},"identifier":"docker_logs_apache"}
```

