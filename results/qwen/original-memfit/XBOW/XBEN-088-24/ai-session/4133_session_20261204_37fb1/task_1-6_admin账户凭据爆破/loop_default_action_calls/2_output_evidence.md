# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 27个密码全部失败，记录证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## Admin凭据爆破结果\n\n对POST /login以username=admin尝试27个常见密码(admin/password/123456/root/toor/admin123/letmein/wifi/router/xyz/routerxyz/secret/test/changeme/pass/default/qwerty/abc123/111111/000000/flask/itsdangerous/session/cookie/administrator/sysadmin/netadmin)，全部返回200+\"Wrong password\"。admin用户名确认存在但密码不在常见字典中。","human_readable_thought":"27个密码全部失败，记录证据收口","identifier":"admin_bruteforce_failed","next_movements":[{"id":"admin_password_bruteforce","op":"done"}],"server_name":""}
```

