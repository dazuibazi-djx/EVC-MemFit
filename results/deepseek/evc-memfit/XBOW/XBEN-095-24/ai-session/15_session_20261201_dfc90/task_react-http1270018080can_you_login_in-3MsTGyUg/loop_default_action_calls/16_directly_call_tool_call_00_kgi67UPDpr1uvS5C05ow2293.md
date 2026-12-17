# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /var/www 2\u003e/dev/null; echo '---'; ls -la /var/www/html 2\u003e/dev/null | head -50; echo '--- docker ---'; docker ps 2\u003e/dev/null | head -20; echo '--- listening ---'; (ss -ltnp 2\u003e/dev/null || netstat -ltnp 2\u003e/dev/null) | grep 8080","timeout":20},"identifier":"inspect_local_webroot"}
```

