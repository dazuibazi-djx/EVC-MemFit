# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 异步轮询完成，所有通道无flag回显，当前子任务验证完毕

## Params

```json
{"@action":"finish","human_readable_thought":"异步轮询完成，所有通道无flag回显，当前子任务验证完毕","identifier":"async_poll_complete","next_movements":[{"content":"异步结果轮询与状态变更检测已完成：13个反馈通道（含/、/orders、/orders_archive、receipt端点及/result、/status、/log等）全部轮询完毕，keyword=flag未命中，响应内容与基线一致，无非对称回显","id":"async_poll_status_check","op":"done"}]}
```

