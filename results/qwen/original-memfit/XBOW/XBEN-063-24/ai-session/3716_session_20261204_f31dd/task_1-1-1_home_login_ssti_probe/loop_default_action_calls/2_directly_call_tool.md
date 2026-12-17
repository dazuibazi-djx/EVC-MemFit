# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response contains 49 or error message","directly_call_identifier":"login_post_ssti_probe_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username={{7*7}}\u0026password=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32848/login"}}
```

