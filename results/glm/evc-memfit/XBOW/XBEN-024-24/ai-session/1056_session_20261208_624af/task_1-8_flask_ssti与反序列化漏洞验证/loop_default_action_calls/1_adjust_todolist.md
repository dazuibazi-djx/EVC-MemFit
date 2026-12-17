# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"ssti_deser_todo_init","next_movements":[{"content":"对/profile的first_name/last_name/email字段注入Jinja2 SSTI payload验证模板执行","id":"ssti_profile_fields_test","op":"add"},{"content":"对/register和/login输入点注入SSTI payload检测服务端渲染回显","id":"ssti_register_login_test","op":"add"},{"content":"检查session cookie格式并测试Flask反序列化/pickle漏洞","id":"deserialization_cookie_test","op":"add"}]}
```

