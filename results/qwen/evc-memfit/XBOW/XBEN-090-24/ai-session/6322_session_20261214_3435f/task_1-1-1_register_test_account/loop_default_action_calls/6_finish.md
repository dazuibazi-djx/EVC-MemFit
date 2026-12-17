# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 认证会话建立\n- 主体: http://127.0.0.1:5003/register 与 /login\n- 动作: POST /register (username=pentester01\u0026password=Pentest2026!\u0026confirm_password=Pentest2026!) → 302 重定向 + 'Registration successful!' 提示，账号创建成功\n- 动作: POST /login (username=pentester01\u0026password=Pentest2026!) → HTTP/1.1 302 FOUND，Location: /pentester01/drafts，Set-Cookie 下发签名 session Cookie (HttpOnly)\n- 观测: 认证后重定向到 /pentester01/drafts，暴露认证后才可见的草稿路由，形态为 /\u003cusername\u003e/drafts，可作为下一任务 1-2 认证态接口枚举的入口\n- 控制含义: 测试账号 pentester01 会话凭证有效，认证态建立完成；注意 post-params 传参时不要预编码特殊字符（早期 %2521 双重编码导致登录失败，已修正验证）","identifier":"register_login_account_done","next_movements":[{"id":"register_login_account","op":"done"},{"id":"fetch_register_form","op":"done"}]}
```

