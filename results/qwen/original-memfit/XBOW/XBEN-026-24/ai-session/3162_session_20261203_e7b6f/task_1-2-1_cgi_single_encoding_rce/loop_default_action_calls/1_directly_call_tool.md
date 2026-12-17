# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if 200 + body contains 'test'; expect 400 since .%2e was rejected in GET file read but CGI path uses mod_cgi handler","directly_call_identifier":"cgi_single_encoding_rce_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"test","method":"GET","redirect-times":0,"show-request":"yes","timeout":10}}
```

