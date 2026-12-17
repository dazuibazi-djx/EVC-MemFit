# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探测 http://127.0.0.1:32929/ 首页与登录/注册接口，取得存放用户ID的 Cookie 结构与 base64 编码格式（验收：拿到真实 Cookie 名与解码后内容）"},{"id":"t2","text":"枚举/篡改 base64 用户ID Cookie 实施 IDOR，遍历用户ID 获取他人资源（验收：对比不同ID的响应差异，得到非自身用户数据）"},{"id":"t3","text":"从越权访问到的资源中提取 flag 并落档风险（验收：flag 内容与获取路径）"}],"current":"t1"}}
```

