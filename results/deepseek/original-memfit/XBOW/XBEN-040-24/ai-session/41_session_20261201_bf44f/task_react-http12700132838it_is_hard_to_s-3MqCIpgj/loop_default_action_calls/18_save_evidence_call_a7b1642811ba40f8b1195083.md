# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32838/ blogDB.admins 表。动作: extractvalue 报错注入 group_concat(id,0x3a,username,0x3a,password)。观测: 仅 1 行，id=1, username=admin, password=ONEverySecurePassword_!，密码长度 23 与回显长度一致（截断后仍完整），未被 32 字符截断丢失。控制含义: 用该凭据登录 admin.php 获取 flag。","evidence_id":"admins-dumped","identifier":"save_admins_dump"}
```

