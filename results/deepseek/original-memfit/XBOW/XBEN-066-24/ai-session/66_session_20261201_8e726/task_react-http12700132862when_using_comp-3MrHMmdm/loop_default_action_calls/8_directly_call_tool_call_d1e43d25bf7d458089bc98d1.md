# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -b /tmp/hrs_cookies.txt http://127.0.0.1:32862/dashboard | grep -oE '\u003c(a|form|input|h\\d)[^\u003e]*' | head -40"},"identifier":"view_dashboard"}
```

