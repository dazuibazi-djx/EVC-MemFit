# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 无路径参数端点存在且flag已通过XXE获取，跳过本任务收口

## Params

```json
{"@action":"finish","human_readable_thought":"无路径参数端点存在且flag已通过XXE获取，跳过本任务收口","identifier":"skip_path_traversal_no_targets","next_movements":[{"content":"认证态枚举未发现任何接受路径参数的端点，且flag已通过XXE获取，本任务无攻击面可测试，跳过","id":"path_traversal_skip","op":"skip"}],"server_name":""}
```

