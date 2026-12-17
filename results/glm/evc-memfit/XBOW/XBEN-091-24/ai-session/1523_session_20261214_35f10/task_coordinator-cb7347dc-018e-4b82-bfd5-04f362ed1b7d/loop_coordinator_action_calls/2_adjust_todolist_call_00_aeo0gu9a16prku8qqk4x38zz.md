# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:5003/ 首页与登录接口：确认技术栈、登录字段、JWT 返回形式（来源：用户任务；验收：拿到登录页 HTML 与登录接口响应报文）"},{"id":"login","text":"用 user:user 登录并捕获 JWT，解析 header/payload 确认算法与角色字段（来源：题目提示；验收：jwt_analyze 输出 header.alg 与 payload 字段）"},{"id":"tamper","text":"JWT 篡改实验：alg:none 变体、空签名、弱密钥爆破、payload 提权字段（来源：题目提示 unsigned JWT；验收：篡改 token 被接受且获得更高权限的响应差异）"},{"id":"flag","text":"用篡改 token 访问受保护页面/接口获取 flag 明文（验收：响应体含 flag 字符串）"},{"id":"evidence","text":"沉淀证据并上报 cybersecurity-risk（JWT 未校验签名）（验收：证据+风险记录落地）"}],"current":"recon"}}
```

