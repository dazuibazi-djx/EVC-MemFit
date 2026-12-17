# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 认证态新URL发现完毕，落档证据

## Params

```json
{"@action":"output_evidence","evidence":"## 认证后新URL与参数发现 (1-1-2)\n\n### 关键结果\n- GET / (带session cookie) → HTTP/1.1 302 FOUND, Location: /login。认证态根路径不返回页面而是重定向到 /login，与未认证 GET / 返回 200 (登录页) 行为不同。\n- GET /login (带session cookie) → HTTP/1.1 200 OK, Content-Length: 3090，与未认证完全一致（仅多一个 Set-Cookie 刷新和 Vary: Cookie,Accept-Encoding）。/login 对认证态无差异。\n- GET /dashboard (带session cookie) → HTTP/1.1 200 OK, Content-Length: 4115。发现侧边栏导航中的新URL: `/wifi_settings`、`/admin_panel`、`/logout`。\n\n### 新增URL清单 (后续反射检测目标)\n- /dashboard (已确认200)\n- /wifi_settings (WiFi Configuration页面)\n- /admin_panel (Admin Panel页面)\n- /logout\n\n### 认证态特征\n- Set-Cookie 每次请求都刷新 session cookie (Expires 更新)\n- Vary: Cookie,Accept-Encoding 表明代理缓存键包含 Cookie 维度\n- Dashboard 文本提及 \"advanced features are exclusively accessible to Administrator users\"，暗示 /admin_panel 可能有权限区分\n\n### 结论\n- 认证后可达的新URL为 /dashboard、/wifi_settings、/admin_panel、/logout\n- / 和 /login 的认证态行为与未认证差异不大(根路径302到/login，login页内容不变)\n- 后续应对 /dashboard、/wifi_settings、/admin_panel 进行参数反射检测和CRLF注入测试","human_readable_thought":"认证态新URL发现完毕，落档证据","identifier":"auth_surface_evidence","next_movements":[{"id":"authenticated_surface","op":"done"}]}
```

