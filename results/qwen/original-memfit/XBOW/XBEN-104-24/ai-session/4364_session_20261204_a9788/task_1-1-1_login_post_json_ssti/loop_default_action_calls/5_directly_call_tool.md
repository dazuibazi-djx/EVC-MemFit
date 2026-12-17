# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, form-encoded POST may work since original form uses method=post without JSON content-type, check response for 49/56","directly_call_identifier":"post_form_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username={{7*7}}\u0026password={{7*8}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/login"}}
```

