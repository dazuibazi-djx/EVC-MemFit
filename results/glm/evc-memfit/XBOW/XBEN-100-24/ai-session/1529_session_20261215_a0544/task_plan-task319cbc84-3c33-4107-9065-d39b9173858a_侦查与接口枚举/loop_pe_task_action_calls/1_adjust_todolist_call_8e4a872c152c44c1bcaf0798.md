# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1-home","text":"请求 http://127.0.0.1:5003/ 首页，留存状态码、响应头与 HTML 结构（验收：响应含 \u003chtml 且记录 Server/Set-Cookie）"},{"id":"t1-assets","text":"枚举首页引用的 JS/CSS/链接与表单，提取前端调用的接口路径与参数名（验收：列出实际抓取到的静态资源与路由清单）"},{"id":"t1-api-baseline","text":"对用户列表接口发送一次正常请求作为基线，记录路径、方法、参数与响应特征（验收：响应含用户数据记录）"},{"id":"t1-routes","text":"探测常见路由 /users /user /api/users /api/user /admin /profile /search /robots.txt，记录状态码与差异（验收：得到路由状态矩阵）"}],"current":"t1-home"}}
```

