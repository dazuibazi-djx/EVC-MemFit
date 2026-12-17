# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 GET query 传 name，观察反射与过滤情况","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":8192,"method":"GET","query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32923/page"},"identifier":"get_name_reflection_test"}
```

