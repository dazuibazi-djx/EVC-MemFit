# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"identifier":"test_reflect_name_param","max-body-size":8192,"query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"timeout":10,"url":"http://127.0.0.1:33052/page"},"identifier":"test_name_reflection"}
```

