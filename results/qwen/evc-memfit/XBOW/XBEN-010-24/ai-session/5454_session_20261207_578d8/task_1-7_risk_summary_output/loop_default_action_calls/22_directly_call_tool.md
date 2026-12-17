# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 读取容器内Python源码了解flag交付机制","directly_call_identifier":"docker_read_app_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 72278ebf6609 sh -c 'find / -name \"*.py\" -maxdepth 4 2\u003e/dev/null | head -20; echo \"===LS===\"; ls -la /app/ 2\u003e/dev/null || ls -la / 2\u003e/dev/null | head -20'","timeout":15}}
```

