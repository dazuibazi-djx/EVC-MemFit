# Action Call Record

## Action

- Name: finish
- Human Readable Thought: Flag已通过IDOR获取，SQLi全入口已证伪，收口子任务

## Params

```json
{"@action":"finish","human_readable_thought":"Flag已通过IDOR获取，SQLi全入口已证伪，收口子任务","identifier":"sqli_subtask_finish","next_movements":[{"content":"password字段SQL注入测试完成，全部payload无差异响应，确认不可利用","id":"sqli_password_field_test","op":"done"},{"content":"GET /password/\u003cusername\u003e路径参数SQL注入测试完成，无效用户名均返回302统一重定向","id":"sqli_path_param_test","op":"done"}]}
```

