# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试剩余LFI向量: php://input POST和直接访问upload/test.png

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试剩余LFI向量: php://input POST和直接访问upload/test.png","identifier":"lfi_batch_test","next_movements":[{"id":"lfi_batch_remaining","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"test_php_input\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST请求尝试php://input伪协议包含, 检查是否触发代码执行\",\"depends_on\":[]},{\"call_id\":\"test_upload_direct\",\"tool_name\":\"do_http_request\",\"call_intent\":\"直接访问/upload/test.png确认Apache是否将upload目录下文件作为PHP解析\",\"depends_on\":[]}]"}
```

