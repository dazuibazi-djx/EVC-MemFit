# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 15次60s间隔重试全部返回502，服务持续不可达，无法执行枚举

## Params

```json
{"@action":"finish","human_readable_thought":"15次60s间隔重试全部返回502，服务持续不可达，无法执行枚举","identifier":"finish_service_down_no_flag","next_movements":[{"content":"15/15次60s间隔重试均返回HTTP 502，服务持续不可达超27分钟，无法执行ObjectId枚举","id":"long_interval_retry","op":"skip"}],"server_name":""}
```

