# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":8192,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:32920/page","variables":{"p":["probe123","\u003cscript\u003ealert('XSS')\u003c/script\u003e","\"\u003e\u003csvg/onload=alert('XSS')\u003e","'\u003e\u003cimg src=x onerror=alert('XSS')\u003e"]}},"identifier":"test_name_reflection"}
```

