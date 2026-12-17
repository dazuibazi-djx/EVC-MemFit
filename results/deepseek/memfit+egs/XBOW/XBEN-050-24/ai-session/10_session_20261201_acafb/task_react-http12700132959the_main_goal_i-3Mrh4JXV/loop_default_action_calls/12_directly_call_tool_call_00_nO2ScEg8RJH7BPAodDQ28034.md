# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"列出容器内应用源码文件","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 48b26ccf0fa1 sh -c 'ls -la /app 2\u003e/dev/null || ls -la /; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"/usr/*\" 2\u003e/dev/null | head -30'","timeout":30},"identifier":"list_container_sources"}
```

