# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若 4455 未存活则改用 setsid 方式重启","directly_call_identifier":"check_redirect_server","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -ltnp | grep 4455; timeout 3 curl -s -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:4455/","timeout":8}}
```

