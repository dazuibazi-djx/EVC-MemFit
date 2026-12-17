# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/301, compare response body size and content to baseline","directly_call_identifier":"header_injection_user_agent_cmd","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: $(id)\nReferer: http://127.0.0.1:32905/\nX-Forwarded-For: 127.0.0.1\nCookie: test=1","method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"}}
```

