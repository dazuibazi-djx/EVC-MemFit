# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查服务器内部信息与真实端口映射","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -tlnp 2\u003e/dev/null | head -30; echo '---'; ps aux | grep -iE 'flask|python|apache|httpd|gunicorn|uwsgi' | grep -v grep | head -20"},"identifier":"check_listeners"}
```

