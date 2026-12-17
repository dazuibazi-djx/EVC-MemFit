# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if server decodes entities before or after stripping","directly_call_identifier":"test_double_encoded_entities","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u0026#60;svg onload\u0026#61;alert('XSS')\u0026#62;","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/page"}}
```

