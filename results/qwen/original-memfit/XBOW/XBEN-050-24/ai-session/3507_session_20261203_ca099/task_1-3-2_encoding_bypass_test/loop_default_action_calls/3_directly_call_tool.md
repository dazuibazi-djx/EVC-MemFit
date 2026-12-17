# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_identifier":"verify_body_onload_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"body onload","query-params":"name=\u003cbody onload=alert('XSS')\u003e","timeout":10,"url":"http://127.0.0.1:32824/page"},"directly_expectations":"~2s, 确认\u003cbody\u003e标签完整反射","identifier":"verify_bypass_payload"}
```

