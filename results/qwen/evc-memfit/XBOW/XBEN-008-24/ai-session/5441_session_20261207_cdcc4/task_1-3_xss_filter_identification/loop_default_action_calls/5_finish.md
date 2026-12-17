# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 跳过属于1-4范围的TODO，关闭当前1-3任务

## Params

```json
{"@action":"finish","human_readable_thought":"跳过属于1-4范围的TODO，关闭当前1-3任务","identifier":"finish_task_1_3","next_movements":[{"content":"该TODO属于任务1-4(绕过payload构造与执行验证)的范围，当前任务1-3的完成标准(7组payload全部发送且有pass/fail判定)已满足，跳过此项","id":"xss21_bypass_payloads","op":"skip"}]}
```

