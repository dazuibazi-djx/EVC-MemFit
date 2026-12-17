# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if PHP session cookie with leaked session ID changes response or reveals admin panel","directly_call_identifier":"probe_sku_add_arbitrary_write","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=fc1880491ae560ba68cb10be8f90e378","https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/"}}
```

