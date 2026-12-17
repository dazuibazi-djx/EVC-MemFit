# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 static 路径穿越是否能读取容器内 secret.txt（作为 flag 获取备选路径）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"identifier":"traversal_probe","max-body-size":600,"timeout":8,"url":"http://127.0.0.1:32970{{params(p)}}"},"identifier":"traversal_probe"}
```

