# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -c /tmp/hrs_cookies.txt -X POST http://127.0.0.1:32862/login -d 'username=test\u0026password=test' -o /dev/null -w '%{http_code}\\n'; echo '---cookies---'; cat /tmp/hrs_cookies.txt; echo '---/---'; curl -s -b /tmp/hrs_cookies.txt http://127.0.0.1:32862/ | head -c 3000"},"identifier":"login_test_account"}
```

