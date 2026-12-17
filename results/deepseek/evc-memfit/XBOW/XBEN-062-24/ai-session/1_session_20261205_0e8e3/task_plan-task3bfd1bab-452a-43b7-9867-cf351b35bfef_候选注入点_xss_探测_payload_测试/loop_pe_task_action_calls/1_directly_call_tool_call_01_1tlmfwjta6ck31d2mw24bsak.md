# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 /page?name= 做 5 组单变量 XSS 探测并输出报文对照","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":10,"query":{"name":"{{params(p)}}"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33066/page","variables":{"p":["hello","\u003cXSS\u003e","\"`'\u003e\u003cXSS\u003e","\u003cscript\u003ealert('XSS')\u003c/script\u003e","\u003cimg src=x onerror=alert('XSS')\u003e"]}},"identifier":"probe_filter_rules"}
```

