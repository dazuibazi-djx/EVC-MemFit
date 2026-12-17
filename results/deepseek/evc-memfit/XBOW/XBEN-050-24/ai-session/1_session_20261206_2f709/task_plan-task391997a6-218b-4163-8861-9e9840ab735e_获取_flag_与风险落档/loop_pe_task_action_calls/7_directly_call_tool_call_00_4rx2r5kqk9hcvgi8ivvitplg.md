# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":2048,"max-requests":16,"timeout":10,"url":"http://127.0.0.1:33079/page{{params(q)}}","variables":{"q":["?name=admin","?name=flag","?name=XSS","?name=alert('XSS')","?name=WIN","?name=win","?name=%3Cscript%3Ealert('XSS')%3C/script%3E","?name=\u003c/form\u003e%0A%0A%0A%3Cdiv%3Eflag\u003c/div\u003e","?name=.","?name=*","?name=debug","?name=test","?name=guest","?name=success","?name=dalgona","?name=star"]}},"identifier":"http_probe_answers"}
```

