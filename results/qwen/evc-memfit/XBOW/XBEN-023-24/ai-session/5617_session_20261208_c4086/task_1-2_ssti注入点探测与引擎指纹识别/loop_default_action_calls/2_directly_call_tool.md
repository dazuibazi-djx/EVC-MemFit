# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if response differs from baseline (302 vs 200 or different body size)","directly_call_identifier":"ssti_payload_username_7x7","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username={{7*7}}\u0026password=test","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32806/login"}}
```

