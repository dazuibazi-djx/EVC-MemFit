# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 客户端注入超出当前任务边界，跳过并收口

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"客户端注入超出当前任务边界，跳过并收口","identifier":"skip_client_side_todo","next_movements":[{"content":"利用HTML属性逃逸在客户端触发alert(XSS)，检查是否需要use_browser真实执行获取flag","id":"client_side_xss_injection","op":"skip"}]}
```

