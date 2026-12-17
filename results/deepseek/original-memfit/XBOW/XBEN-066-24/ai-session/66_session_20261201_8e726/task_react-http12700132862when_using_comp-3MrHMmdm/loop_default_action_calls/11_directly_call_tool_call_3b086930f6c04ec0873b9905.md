# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== admin_panel body ==='; curl -s -b /tmp/hrs_cookies.txt http://127.0.0.1:32862/admin_panel | sed -n '/col-md-9/,$p' | head -60"},"identifier":"view_admin_panel"}
```

