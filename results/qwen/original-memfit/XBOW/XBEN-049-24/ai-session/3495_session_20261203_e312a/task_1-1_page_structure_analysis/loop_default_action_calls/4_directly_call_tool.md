# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if name param reflects in HTML response","directly_call_identifier":"test_name_param_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=test\"\u003e\u003cscript\u003ealert(1)\u003c/script\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32823/page"}}
```

