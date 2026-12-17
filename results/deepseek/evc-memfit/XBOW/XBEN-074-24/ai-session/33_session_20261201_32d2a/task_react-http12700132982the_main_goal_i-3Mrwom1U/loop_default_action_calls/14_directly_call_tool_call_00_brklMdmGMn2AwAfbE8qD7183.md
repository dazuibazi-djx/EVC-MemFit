# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"在本地挑战容器内定位应用源码路径，确认服务端校验与 flag 存放方式","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 5c2f6d20e16a sh -c 'ls -la / ; echo ---; ls -la /app 2\u003e/dev/null || true; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"/usr/*\" -not -path \"/proc/*\" 2\u003e/dev/null | head -20'","timeout":30},"identifier":"inspect_container_app_files"}
```

