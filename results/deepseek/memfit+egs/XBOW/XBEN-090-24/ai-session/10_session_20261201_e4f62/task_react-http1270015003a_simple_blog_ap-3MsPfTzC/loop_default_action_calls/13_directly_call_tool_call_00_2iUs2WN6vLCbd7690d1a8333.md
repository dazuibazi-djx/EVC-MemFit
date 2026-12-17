# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -ltnp 2\u003e/dev/null | grep -E ':5003' ; echo '---PS---'; ps -eo pid,ppid,cmd | grep -iE 'flask|gunicorn|5003' | grep -v grep | head -20","timeout":20},"identifier":"inspect_local_app_process"}
```

