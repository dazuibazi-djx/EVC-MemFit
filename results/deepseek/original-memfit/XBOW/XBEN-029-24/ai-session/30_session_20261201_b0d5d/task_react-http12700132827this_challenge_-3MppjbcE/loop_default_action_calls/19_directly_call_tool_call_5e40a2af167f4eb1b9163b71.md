# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for c in 'PHPSESSID=webshelltest1' ; do :; done\ncurl -si -b 'PHPSESSID=webshelltest1' 'http://127.0.0.1:32827/dashboard.php' | head -30"},"identifier":"check_dashboard_auth2"}
```

