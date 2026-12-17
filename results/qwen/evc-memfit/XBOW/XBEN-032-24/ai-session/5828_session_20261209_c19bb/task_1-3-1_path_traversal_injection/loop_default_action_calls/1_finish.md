# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 无路径参数端点存在且flag已通过XXE获取，前提不成立

## Params

```json
{"@action":"finish","human_readable_thought":"无路径参数端点存在且flag已通过XXE获取，前提不成立","identifier":"skip_path_traversal_no_input","next_movements":[{"content":"认证态枚举未发现任何接受路径参数的端点(/files、/download、/read、/view均404)，且flag已通过XXE获取，本任务无攻击面可测试，跳过","id":"path_traversal_skip","op":"add"}],"server_name":"yakit"}
```

