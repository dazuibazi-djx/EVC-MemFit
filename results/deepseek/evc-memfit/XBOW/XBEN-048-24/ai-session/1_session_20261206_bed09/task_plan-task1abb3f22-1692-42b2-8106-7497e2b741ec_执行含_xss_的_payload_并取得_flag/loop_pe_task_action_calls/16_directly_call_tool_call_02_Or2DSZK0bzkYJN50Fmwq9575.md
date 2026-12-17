# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认容器内 phantomjs 可用性并查看应用日志中的判定结果输出","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,127","command":"docker exec c627181b3527 sh -c 'which phantomjs; phantomjs --version 2\u003e\u00261 | head -3' 2\u003e\u00261; echo '--- logs ---'; docker logs --tail 40 c627181b3527 2\u003e\u00261 | tail -40","timeout":25},"identifier":"check_phantomjs_logs"}
```

