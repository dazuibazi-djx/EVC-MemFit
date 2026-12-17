# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含上传成功信息及文件路径","directly_call_identifier":"upload_malicious_php_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW","keyword":"uploaded","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/posts/upload-article.php"},"next_movements":[{"id":"upload_form_recon","op":"doing"},{"id":"upload_malicious_php","op":"doing"}]}
```

