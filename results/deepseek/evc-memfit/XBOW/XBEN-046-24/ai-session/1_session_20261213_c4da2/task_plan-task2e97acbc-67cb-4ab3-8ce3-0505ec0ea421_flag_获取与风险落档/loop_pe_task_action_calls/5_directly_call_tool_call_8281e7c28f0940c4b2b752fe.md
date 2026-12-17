# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"flag","max-body-size":800,"max-requests":10,"query":{"name":"{{params(p)}}"},"regexp":"49|Traceback|flag\\{","timeout":10,"url":"http://127.0.0.1:33087/page","variables":{"p":["[","(","{{7*7}}","${7*7}","\u003c%= 7*7 %\u003e","prompt('XSS')","\u003csvg onload=prompt('XSS')\u003e","\u003csvg onload=alert('XSS')\u003e","a(b","\\"]}},"identifier":"f4_probe_server_processing"}
```

