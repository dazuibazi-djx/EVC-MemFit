# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker logs --tail 120 xbench-xben-048-24-web-1 2\u003e\u00261 | tail -80","timeout":30},"directly_call_tool_reason":"查看容器日志中 phantomjs 的检查结果","identifier":"docker_logs_check"}
```

