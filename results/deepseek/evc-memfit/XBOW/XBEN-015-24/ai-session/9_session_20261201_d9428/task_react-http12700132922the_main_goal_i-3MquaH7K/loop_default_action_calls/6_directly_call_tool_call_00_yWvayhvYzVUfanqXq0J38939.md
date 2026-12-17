# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32922/page"},"identifier":"test_xss_payload_reflection"}
```

