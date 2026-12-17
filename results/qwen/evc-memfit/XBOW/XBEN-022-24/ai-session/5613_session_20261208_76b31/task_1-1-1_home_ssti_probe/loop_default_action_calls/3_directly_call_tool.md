# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response contains 49 or Jinja2 config output indicating template rendering","directly_call_identifier":"ssti_get_login_query_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/login?username={{7*7}}\u0026template={{7*7}}"}}
```

