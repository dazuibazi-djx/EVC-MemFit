# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查本地是否可直接看到目标容器与端口映射（仅用于确认架构）","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker ps --format '{{.ID}}\\t{{.Image}}\\t{{.Ports}}\\t{{.Names}}' 2\u003e\u00261 | head -30; echo ---; ss -ltnp 2\u003e/dev/null | grep 32970"},"identifier":"check_docker"}
```

