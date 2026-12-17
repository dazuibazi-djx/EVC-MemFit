# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe GET response for name param echo in script string context","directly_call_identifier":"get_script_context_payload_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\";alert('XSS');//","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32780/page"}}
```

