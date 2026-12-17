# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_enum_usernames_negative","next_movements":[{"content":"常见用户名枚举完成，仅test用户存在，无法获取其他user_id合法session","id":"enum_other_usernames","op":"done"},{"content":"IDOR测试结论：order_id存在IDOR但receipt内容为Lorem ipsum无flag；JWT伪造与用户名枚举均失败，当前路径无法获取flag","id":"idor_conclusion","op":"done"},{"content":"user_id批量Fuzz已完成(任务1-3)，order_id批量Fuzz已完成，均无flag产出","id":"idor_batch_fuzz","op":"done"}]}
```

