# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 密码爆破与参数篡改全部证伪，收口子任务

## Params

```json
{"@action":"finish","human_readable_thought":"密码爆破与参数篡改全部证伪，收口子任务","identifier":"finish_flag_pwd_brute","next_movements":[{"content":"Flask SECRET_KEY暴力破解，伪造user_id=10052的session cookie获取flag用户dashboard数据","id":"flask_secret_key_crack","op":"add"},{"content":"对/password/\u003cusername\u003e的password字段尝试SQL注入（username字段已证伪但password未测）","id":"sqli_password_field","op":"add"}]}
```

