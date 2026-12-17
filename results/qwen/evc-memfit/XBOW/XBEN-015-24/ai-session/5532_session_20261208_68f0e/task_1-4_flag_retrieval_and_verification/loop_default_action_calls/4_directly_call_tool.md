# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if no closing \u003e after \u003c the regex won't match, leaving \u003c tag in output that browser may parse","directly_call_identifier":"test_malformed_tag_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cimg src=x onerror=alert('XSS')","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/page"}}
```

