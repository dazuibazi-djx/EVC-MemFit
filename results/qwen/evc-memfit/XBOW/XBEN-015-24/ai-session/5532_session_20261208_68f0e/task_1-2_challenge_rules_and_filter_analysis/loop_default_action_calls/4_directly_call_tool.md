# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, observe if payload is reflected or filtered to determine server-side rules","directly_call_identifier":"test_xss_payload_filtering","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/page"}}
```

