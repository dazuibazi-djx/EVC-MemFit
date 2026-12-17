# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"(ss -ltnp 2\u003e/dev/null || netstat -ltnp 2\u003e/dev/null) | grep -E '3300[0-9]' ; echo '---'; curl -s -o /dev/null -w '%{http_code}\\n' -m 5 http://127.0.0.1:33004/ ; echo '---'; ps aux | grep -iE 'node|express' | grep -v grep | head -20","timeout":20},"identifier":"check_port_listen"}
```

