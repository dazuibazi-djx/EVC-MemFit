# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when both path traversal probes return status codes","directly_call_identifier":"images_path_traversal_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32810","concurrent":4,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"content":"测试 /images/ 目录路径解析异常","id":"images_dir_listing","op":"doing"}]}
```

