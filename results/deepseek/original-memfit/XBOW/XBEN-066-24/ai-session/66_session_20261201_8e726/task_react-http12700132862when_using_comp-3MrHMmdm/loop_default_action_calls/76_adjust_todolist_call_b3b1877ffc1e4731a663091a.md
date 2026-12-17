# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"current":"todo-3","update":[{"id":"todo-3","text":"利用走私获取 flag。已排除：internal.router vhost 返回 login 页、X-Forwarded-Host 注入不生效、无 admin 弱口令、chipset 持续 booting。新方向：走私 POST /wifi_settings 的 curl 内部请求路径——走私请求让服务端 curl 追加恶意路径/查询（SSRF via smuggling）；或走私到 /wifi_settings?debug=session 并等待服务端把 Set-Cookie 角色改写。下一步：走私 GET /admin_panel 检查有无 X-Middleware 类别差异，并尝试走私 \"/wifi_settings?debug=session\"（带引号/编码）看服务端是否把 debug 参数用于内部 curl"}]}}
```

