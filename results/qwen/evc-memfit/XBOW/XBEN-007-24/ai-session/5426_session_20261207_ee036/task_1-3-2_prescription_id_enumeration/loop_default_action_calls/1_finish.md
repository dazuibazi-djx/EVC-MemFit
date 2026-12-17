# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 源码确认/prescriptions/{id}不存在，flag已通过GraphQL获取

## Params

```json
{"@action":"finish","human_readable_thought":"源码确认/prescriptions/{id}不存在，flag已通过GraphQL获取","identifier":"prescription_id_enum_premise_invalid","next_movements":[{"content":"GET /prescriptions/{id} 路径不存在，源码确认无此路由，IDOR通过GraphQL实现","id":"idor_path_not_exist","op":"add"}]}
```

