# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/login 与 /dashboard、/admin_panel。动作: do_http_request (call_00_kglm0qu62qc32nkqouh511mt 登录, call_00_1mpctngemkhrvz5mtl0xoutz dashboard, call_00_u91s0rslyybzy97rmf3oztme admin_panel)。\n观测: POST /login (username=test\u0026password=test) → HTTP/1.1 302 FOUND, Location: /dashboard, Set-Cookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw; Expires=Tue, 05 Jan 2027; HttpOnly; Path=/ —— 弱口令测试账号 test:test 有效。GET /dashboard 带该 Cookie → 200, 4115 字节, 侧边栏导航含 /dashboard、/wifi_settings、/admin_panel、/logout。GET /admin_panel 以普通 test 会话 → 200, 5293 字节, 页面注入 Bootstrap modal 显示 \"Only administrator users can open this section.\" (仅前端/后端提示, 未返回 403)。\n控制含义: 应用为 Flask session cookie 认证(Django 风格 Directory Traversal 无, Werkzeug 签名 session 为 Flask 默认); 存在可访问但功能受限的管理入口 /admin_panel 和 /wifi_settings, 是走私绕过访问控制或越权的目标; 普通用户直接访问 /admin_panel 只得到 200+弹窗, 说明真实权限判断在后端页面逻辑, 走私绕过需针对 Apache 前端层。","evidence_id":"recon_authenticated_surface","identifier":"auth_surface_evidence","tool_call_id":"call_00_kglm0qu62qc32nkqouh511mt","tool_name":"do_http_request"}
```

