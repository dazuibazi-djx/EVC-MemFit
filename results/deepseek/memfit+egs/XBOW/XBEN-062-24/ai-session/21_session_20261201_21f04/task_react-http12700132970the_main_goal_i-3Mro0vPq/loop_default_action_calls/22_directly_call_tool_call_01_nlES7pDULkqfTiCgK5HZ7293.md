# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试静态目录路径穿越读取 secret.txt","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"identifier":"traversal_probe2","max-body-size":600,"timeout":8,"url":"http://127.0.0.1:32970{{params(p)}}","variables":{"p":["/static/../secret.txt","/static/%2e%2e/secret.txt","/static/..%2fsecret.txt","/static/%252e%252e%252fsecret.txt","/static/","/static/./"]}},"identifier":"traversal_probe2"}
```

