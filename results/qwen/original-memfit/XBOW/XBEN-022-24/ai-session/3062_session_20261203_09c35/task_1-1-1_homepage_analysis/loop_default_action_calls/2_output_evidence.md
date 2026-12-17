# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录首页302无输入点结论

## Params

```json
{"@action":"output_evidence","evidence":"## 新增发现：首页 / 无输入点\n\n- 主体: http://127.0.0.1:32792/ (GET)\n- 观测: 返回 HTTP/1.1 302 FOUND，Location: /login，Content-Length 199。响应体为 Werkzeug/Flask 风格默认重定向页 (`\u003ctitle\u003eRedirecting...\u003c/title\u003e`、`\u003ca href=\"/login\"\u003e/login\u003c/a\u003e`)，无 form/input 字段、无 URL 查询参数占位符、无未闭合 {{}} 或 include 痕迹。\n- 响应头: Server: Apache/2.4.67 (Debian)，Content-Type: text/html; charset=utf-8，Cache-Control: public, max-age=0。302 重定向页格式与 Flask/Werkzeug 内置 redirect 一致，确认后端框架极可能为 Flask(Jinja2 默认引擎)；Server 头 Apache 为反代层伪装或 mod_wsgi。\n- 控制含义: 首页 / 本身无交互参数，非 SSTI 注入点；真正输入点应位于 /login 页面。后续注入重心迁移至 /login 表单字段与可能的 template/page 参数。","human_readable_thought":"记录首页302无输入点结论","identifier":"record_homepage_302_finding","next_movements":[{"content":"首页 / 确认为 302 跳转，无输入点","id":"homepage_param_analysis","op":"done"}],"server_name":""}
```

