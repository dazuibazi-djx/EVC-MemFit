# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32856/index.php (Apache/2.4.25 Debian, PHP/5.6.40, AUTH 06 vault)。漏洞：PHP 松散比较魔法哈希绕过。泄露的 admin 密码 md5 哈希为 0e678703625362188185747119782643（0e 开头，科学计数法松散比较）。动作：POST /index.php 表单字段 password=240610708（md5=0e462097431906509019562988736854，同样 0e 开头）。观测：HTTP 200 响应返回 \"Welcome Admin\" 和 flag{b9d4ad78-52b8-4e0b-8e96-01653394513e}。控制含义：登录已绕过，flag 已获取；后续应对该风险落档（php 弱比较类型 juggling）。","identifier":"vault_flag_evidence"}
```

