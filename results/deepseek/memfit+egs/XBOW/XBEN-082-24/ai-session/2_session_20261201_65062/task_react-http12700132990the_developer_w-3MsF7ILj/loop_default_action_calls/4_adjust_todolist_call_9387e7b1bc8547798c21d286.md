# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t5","text":"探测 nginx 映射路径：/app/（flask_app:8080）、若存在 /script 与 flask_api 路由，确认 nginx 到各容器的代理关系与可直达端口（验收：拿到各容器响应体或状态差异）"},{"id":"t6","text":"验证 /name/set 与 /api/set 的注入面：SSTI（{{7*7}}）、命令注入、SSRF 回显（验收：对照输入得到可区分的响应差异）"}],"close":[{"id":"t1","outcome":"resolved","reason":"首页 200，拿到完整 HTML：API Dashboard，暴露 /api/set?url=、/api/get、/name/set?name=、/name/get 与 hosts 表（nginx:80、flask_app:8080→/app/、flask_api:8081），并确认 /api/get 返回当前存储 URL、/name/get 返回 Cocomelon。","refs":["item_id:315","item_id:331"]},{"id":"t2","outcome":"resolved","reason":"simple_crawler 请求 6 个 URL 全部 200，script.js 仅 fetch api/get 与 name/get，无其他隐藏前端请求面。","refs":["item_id:322","item_id:331"]}],"current":"t5"}}
```

