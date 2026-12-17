# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -sv http://127.0.0.1:32862/login -o /tmp/hrs_login.html 2\u003e\u00261 | head -40; echo '---BODY---'; cat /tmp/hrs_login.html; echo; curl -sv -X POST http://127.0.0.1:32862/login -d 'username=admin\u0026password=admin' 2\u003e\u00261 | head -40"},"identifier":"fetch_login_page"}
```

