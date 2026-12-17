# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/301, compare response to baseline for command injection indicators","directly_call_identifier":"param_pollution_post_body_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Content-Type: application/x-www-form-urlencoded","method":"POST","query-params":"cmd=whoami\u0026cmd=id","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"}}
```

