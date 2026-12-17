# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ps aux | grep -i -E '33001|flask|gunicorn|apache2|httpd' | grep -v grep | head -30; echo '---'; (ss -ltnp 2\u003e/dev/null || netstat -ltnp 2\u003e/dev/null) | head -20"},"identifier":"check_local_process"}
```

