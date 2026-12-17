# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探测 http://127.0.0.1:32980/ 根页面：获取登录表单结构、Cookie/JS、响应头与框架指纹（验收：拿到一手 HTTP 响应原文与关键参数名）"},{"id":"t2","text":"枚举同源路径/JS/接口，定位隐藏入口、备份文件或未授权 API（验收：发现可访问的非登录页资源或接口列表）"},{"id":"t3","text":"针对登录表单实施绕过（SQLi/NoSQLi/默认口令/参数篡改/客户端校验绕过），确认真实登录态（验收：获得带 flag 或受保护页面的响应）"},{"id":"t4","text":"获取 flag 并落档证据与安全风险（验收：flag 原文 + 复现请求）"}],"current":"t1"}}
```

