# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"url":"http://127.0.0.1:32813/page"},"identifier":"test_xss_double_script"}
```

