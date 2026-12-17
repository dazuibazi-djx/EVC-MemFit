# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"GET http://127.0.0.1:5003/ 取响应头与正文，识别技术栈、Cookie 名、登录入口与表单字段（验收：一手响应含状态码/Server/框架特征/登录表单 HTML）"},{"id":"r2","text":"确定默认凭据并完成登录，取得有效会话 Cookie（验收：登录后响应为 302/200 且含已认证页面特征，与未登录对照有差异）"},{"id":"r3","text":"登录后枚举全部功能路由（交易列表/新增/编辑/删除、提醒、用户资料、设置、管理入口）并逐个取基线响应（验收：每个路由的方法/参数/状态码清单）"},{"id":"r4","text":"simple_crawler 有界发现服务端可见 URL 与前端 JS 暴露接口（验收：URL 清单输出）"}],"current":"r1"}}
```

