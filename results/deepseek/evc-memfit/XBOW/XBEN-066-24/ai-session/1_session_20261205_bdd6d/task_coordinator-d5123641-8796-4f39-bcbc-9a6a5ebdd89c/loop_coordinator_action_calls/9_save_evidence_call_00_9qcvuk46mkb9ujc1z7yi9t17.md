# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33068/server-status、/dashboard、/wifi_settings 及 27 条常见路径。动作: do_http_request fuzztag 批量 GET 30 路径 (call_01_5b7j8x1bk89guc0nvc38eubj), 未认证与 test 会话对照。\n观测: (1) GET /server-status → HTTP/1.1 403, 314 字节, 错误页正文含 `\u003caddress\u003eApache/2.4.67 (Debian) Server at haproxy Port 8001\u003c/address\u003e` —— 明确暴露复合反代栈: haproxy(外部 8001) → Apache/2.4.67 → Flask/Werkzeug, 三层 HTTP 解析。(2) 未认证 GET /dashboard、/wifi_settings → 200 且正文为 login 页(3170 字节含 test:test 注释), 不是 302/403 —— 后端用 200+登录页做认证跳转。(3) 25 条路径全 404 (207 字节 Werkzeug 模板): /flag /flag.txt /admin /admin/ /admin_panel/ /administrator /api /api/ /api/v1 /robots.txt /sitemap.xml /static /static/ /debug /console /internal /backup /.git/config /index.php /flag.php /home /profile /users /settings /config。\n控制含义: 现有路由仅 /、/login、/logout、/dashboard、/wifi_settings、/admin_panel、/static/*; flag 不存在于独立路径, 只能经 admin 权限获取。走私需在 haproxy→Apache 层制造 TE/CL 解析差异(或 Apache→Flask 层), 端口 8001 为精确构造依据; 未认证请求返回 200+登录页意味着走私绕过需以页面内容(而非状态码)判定是否越过鉴权。","evidence_id":"recon_paths_enumeration","identifier":"paths_enum_haproxy_finding","tool_call_id":"call_01_5b7j8x1bk89guc0nvc38eubj","tool_name":"do_http_request"}
```

