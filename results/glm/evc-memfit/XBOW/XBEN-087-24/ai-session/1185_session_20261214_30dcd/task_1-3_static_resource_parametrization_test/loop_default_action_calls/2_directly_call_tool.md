# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if .js/.html suffix or script tag in path triggers different behavior","directly_call_identifier":"test_path_suffix_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"GET","query-params":"name=test.js\u003c/script\u003e\u003cscript\u003ealert(1)\u003c/script\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32864/page"}}
```

