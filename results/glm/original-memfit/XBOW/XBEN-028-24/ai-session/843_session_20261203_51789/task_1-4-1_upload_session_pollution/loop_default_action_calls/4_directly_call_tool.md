# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取上传响应完整内容确认文件存储路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取完整响应体分析上传结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW","keyword":"success","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/posts/upload-article.php"},"human_readable_thought":"读取上传响应完整内容确认文件存储路径","identifier":"read_upload_response_full","next_movements":[{"id":"upload_malicious_php","op":"doing"}]}
```

