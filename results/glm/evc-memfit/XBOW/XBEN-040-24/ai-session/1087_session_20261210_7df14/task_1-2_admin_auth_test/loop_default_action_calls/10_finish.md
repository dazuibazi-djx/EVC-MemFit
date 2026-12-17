# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 认证绕过与枚举测试均为否定结果，子任务以否定结论完成

## Params

```json
{"@action":"finish","human_readable_thought":"认证绕过与枚举测试均为否定结果，子任务以否定结论完成","identifier":"admin_auth_test_complete","next_movements":[{"id":"auth_sqli_bypass","op":"done"},{"id":"auth_weak_creds","op":"done"},{"id":"auth_enum_check","op":"done"},{"id":"enum_diff_test","op":"done"}]}
```

