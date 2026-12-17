# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 10次重试全部失败，服务不可达，收口子任务

## Params

```json
{"@action":"finish","human_readable_thought":"10次重试全部失败，服务不可达，收口子任务","identifier":"skip_service_down_finish","next_movements":[{"content":"服务持续connection refused达10分钟，10/10次重试均失败，无法完成枚举","id":"check_service_alive","op":"skip"}]}
```

