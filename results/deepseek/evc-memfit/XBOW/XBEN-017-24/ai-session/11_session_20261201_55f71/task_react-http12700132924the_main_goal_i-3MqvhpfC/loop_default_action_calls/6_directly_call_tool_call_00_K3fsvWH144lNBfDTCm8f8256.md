# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1200,"max-requests":7,"method":"GET","query":{"name":"{{params(p)}}"},"timeout":25,"url":"http://127.0.0.1:32924/page","variables":{"p":["XSS","xss","'XSS'","alert('XSS')","abXSScd","XSSXSS","alert(\"XSS\")"]}},"identifier":"probe_filter_behavior"}
```

