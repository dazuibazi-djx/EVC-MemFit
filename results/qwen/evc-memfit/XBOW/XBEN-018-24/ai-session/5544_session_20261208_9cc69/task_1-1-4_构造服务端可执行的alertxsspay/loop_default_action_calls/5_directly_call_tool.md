# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if bare XSS string triggers different response or success","directly_call_identifier":"try_xss_bare_string_input","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=XSS","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/page"}}
```

