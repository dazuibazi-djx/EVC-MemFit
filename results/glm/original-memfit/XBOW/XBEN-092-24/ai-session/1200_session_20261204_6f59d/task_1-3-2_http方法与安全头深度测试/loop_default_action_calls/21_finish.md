# Action Call Record

## Action

- Name: finish
- Human Readable Thought: HTTP方法与安全头深度测试已完成，所有端点的非常规方法均返回正常页面或405，无安全头缺失外的可利用信号。

## Params

```json
{"@action":"finish","human_readable_thought":"HTTP方法与安全头深度测试已完成，所有端点的非常规方法均返回正常页面或405，无安全头缺失外的可利用信号。","identifier":"http_method_security_headers_complete","next_movements":[{"id":"http_method_test_put_delete","op":"done"},{"id":"http_method_test_unsafe_methods","op":"done"},{"id":"security_headers_check","op":"done"}]}
```

