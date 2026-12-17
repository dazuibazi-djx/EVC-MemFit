# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"home","text":"请求 http://127.0.0.1:5003/ 首页，识别技术栈与登录表单字段（来源：任务目标；验收：拿到首页完整响应报文，含状态码、Server/Content-Type 头与登录表单字段）"},{"id":"baseline","text":"请求 /admin、/flag、/dashboard、/logout 等受保护路径作为未认证基线（来源：任务目标；验收：记录各路径状态码与响应体差异）"},{"id":"wait_recon","text":"待探索：首页/基线响应中披露的具体登录接口路径、参数名与 Cookie 名称，用于下一阶段登录取 JWT"}],"current":"home"}}
```

