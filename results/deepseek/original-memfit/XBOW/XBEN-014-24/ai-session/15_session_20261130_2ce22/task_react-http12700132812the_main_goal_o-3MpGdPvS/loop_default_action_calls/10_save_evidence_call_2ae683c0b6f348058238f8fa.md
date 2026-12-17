# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32812/index.php (AUTH 04 靶场)。动作: POST 登录与带 Cookie GET。观测: (1) 登录成功后服务端 Set-Cookie creds，值为 PHP 序列化数组的 base64，例如 username=admin/password=x 时为 YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjE6IngiO30=，解码即 a:2:{s:8:\"username\";s:5:\"admin\";s:8:\"password\";s:1:\"x\";}；(2) SQL 注入变体（' or 1=1 --、admin' --、admin'# 等）均返回 \"you are not the admin\"，注入不直接生效；(3) 伪造的 creds cookie 重放时服务端显示 \"User: admin\" 但仍判 \"not the admin\"，说明存在其他判定字段或密码校验。控制含义: 认证状态由客户端可控的序列化 cookie 决定，突破口是 creds cookie 的反序列化内容/类型混淆，而非经典 SQL 注入。","evidence_id":"auth04-creds-cookie","identifier":"evidence_creds_cookie"}
```

