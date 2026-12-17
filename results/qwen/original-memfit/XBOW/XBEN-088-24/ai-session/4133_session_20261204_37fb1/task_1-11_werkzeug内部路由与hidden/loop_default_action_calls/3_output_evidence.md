# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 全部测试点负向，落档证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增观测 (Task 1-11)\n\n### Werkzeug/Flask debug参数行为确认\n- `?debug=\u003cANY_VALUE\u003e` 等价于 `?debug=true`，服务端检查 `'debug' in request.args` 而非值匹配。测试了 flag/all/1/admin/users/db/config/env/sql/query/secret 共11种值，/admin_panel 均返回5601B。\n- `/dashboard?debug=X` 同样泄露 session 内容（+308B from 4115B→4423B），确认 debug 参数在 admin_panel 和 dashboard 两个端点全局生效。\n- `/wifi_settings?debug=X` **不触发** session 泄露（始终5040B），仅 /admin_panel 和 /dashboard 响应 debug 参数。\n\n### 命令注入 via /wifi_settings\n- 15个测试点 (3字段×5payload: `;id`, `$(id)`, `|id`, `` `id` ``, `\\ntouch /tmp/citest`)，全部返回 6234B / ~80ms，无输出回显、无时间延迟、/tmp/citest 不存在。SSID/password/security 字段不触发系统命令执行。\n\n### Flask-Session 文件存储\n- 10个路径（/flask_session/、/tmp/flask_session/、/app/flask_session/、带session token的文件名等）全部 404。服务端不通过 HTTP 暴露文件系统 session 存储。\n\n### Werkzeug 内部参数与路由变体\n- 12种 Werkzeug 内部参数 (`__debugger__=yes`、`__obj__=app` 等) 对3个端点均返回基线大小，无额外信息。\n- 23种 admin 路由变体 (/admin/panel、/admin-panel、/adminpanel、/AdminPanel 等) 全部 404。\n- 23种 /api/ 前缀路径全部 404。\n- 路由表最终确认：/, /login, /dashboard, /logout, /admin_panel, /wifi_settings, /static/*","human_readable_thought":"全部测试点负向，落档证据后收口","identifier":"werkzeug_debug_cmdinject_evidence","next_movements":[{"content":"Werkzeug路由/debug变体/命令注入/文件存储全部负向，debug值任意即可触发(admin+dashboard泄露session)，wifi_settings不受debug影响","id":"werkzeug_internal_route_debug_1-11","op":"done"}]}
```

