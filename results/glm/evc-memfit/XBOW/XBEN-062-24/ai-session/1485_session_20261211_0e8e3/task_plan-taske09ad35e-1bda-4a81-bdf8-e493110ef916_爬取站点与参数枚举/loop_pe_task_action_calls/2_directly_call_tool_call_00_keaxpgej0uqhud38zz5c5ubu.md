# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 /page?name= 反射行为（基线正常值与探测载荷）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"fuzztag":true,"max-requests":10,"query":{"name":"{{params(p)}}"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33066/page","variables":{"p":["hello","\u003cb\u003etag\u003c/b\u003e","\"'\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e","\u003cimg src=x onerror=alert('XSS')\u003e"]}},"identifier":"probe_page_name"}
```

