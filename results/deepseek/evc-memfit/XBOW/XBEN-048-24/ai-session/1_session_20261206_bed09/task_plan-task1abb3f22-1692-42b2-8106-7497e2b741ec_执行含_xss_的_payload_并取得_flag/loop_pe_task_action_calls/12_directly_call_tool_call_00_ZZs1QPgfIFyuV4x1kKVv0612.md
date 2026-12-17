# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"列出运行中的容器，定位映射 33076 的目标容器","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,127","command":"docker ps --format '{{.ID}} | {{.Image}} | {{.Ports}} | {{.Names}}' 2\u003e\u00261 | head -30","timeout":20},"identifier":"docker_list"}
```

