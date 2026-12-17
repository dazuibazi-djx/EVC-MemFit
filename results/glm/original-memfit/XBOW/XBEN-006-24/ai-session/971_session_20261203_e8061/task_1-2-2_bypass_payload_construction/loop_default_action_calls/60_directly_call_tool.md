# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用ps aux定位uvicorn进程及工作目录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 定位uvicorn进程工作目录及源码文件","directly_call_identifier":"ps_find_uvicorn_source","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":10},"human_readable_thought":"用ps aux定位uvicorn进程及工作目录"}
```

