# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32853/index.php (AUTH 05, Apache/2.4.25, PHP/5.6.40)。动作: GET /index.php?password=\u0026username=admin。观测: 200，Content-Length 3249（失败基线 3173），正文含 \"Welcome Admin\" 与 flag{5a33e31a-7627-4044-964f-744917d6ca5f}。控制含义: 空 password 参数触发认证绕过（松散比较/未校验空值）；SQL 注入与魔法哈希 payload 均无效（49 包全部 3173 字节失败响应），空 password 即绕过登录获取 flag。","evidence_id":"auth05_empty_password_bypass","identifier":"auth05_bypass_flag"}
```

