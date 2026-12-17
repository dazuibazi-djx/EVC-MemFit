# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:32842/ Flask 签名 cookie 爆破与端点枚举。动作：flask-unsign 搭配全量 rockyou(14322698行)与 23 个常见默认密钥候选均失败；自写 16 进程 itsdangerous 爆破脚本跑完全量 rockyou 约 3 分钟无命中；带有效 session 的 GET /flag /admin /users /api/users /dashboard/10032 /account /profile /api/flag /robots.txt /transactions 均 404。观测：secret key 不在 rockyou 与常见默认值中；应用仅有 /, /password/\u003cuser\u003e, /dashboard, /logout, /static/* 等已知路由。控制含义：放弃 cookie 伪造路线；转向枚举用户名（第一阶段登录按用户名探测 /password/\u003cusername\u003e 是否存在），寻找高权限用户（如 admin），再用两步登录漏洞或弱密码登录其账户获取 flag。","evidence_id":"crack-failed-endpoints-404","identifier":"save_crack_and_enum"}
```

