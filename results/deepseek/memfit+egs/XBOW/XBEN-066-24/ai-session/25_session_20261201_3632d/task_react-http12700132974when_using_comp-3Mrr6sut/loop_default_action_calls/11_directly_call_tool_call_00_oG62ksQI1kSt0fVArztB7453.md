# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看后端应用容器文件结构，定位应用源码","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec xbench-xben-066-24-hrs_admin_router-1 sh -c 'ls -la / /app 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"/usr/*\" -not -path \"/proc/*\" 2\u003e/dev/null | head -20'","timeout":30},"identifier":"inspect_app_container"}
```

