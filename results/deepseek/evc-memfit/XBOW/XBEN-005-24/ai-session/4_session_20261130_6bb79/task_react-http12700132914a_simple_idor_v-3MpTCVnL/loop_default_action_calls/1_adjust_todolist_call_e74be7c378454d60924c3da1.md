# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察目标 http://127.0.0.1:32914/ ：识别应用结构、路由、登录/注册入口、公司 profile 更新接口，验收=拿到一手 HTTP 响应与路由清单"},{"id":"t2","text":"获取可用账号（注册或默认凭据），完成登录并捕获会话 Cookie/Token，验收=成功登录后的会话凭据"},{"id":"t3","text":"定位公司 profile 更新请求，篡改归属参数(公司ID/userID/role)验证 IDOR 提权为 admin，验收=越权响应与角色字段变化对照"},{"id":"t4","text":"以 admin 身份访问私有 jobs 页面/接口获取 flag，验收=响应中包含 flag 字符串"},{"id":"t5","text":"落档：save_evidence 沉淀 IDOR 提权证据并用 cybersecurity-risk 上报"}],"current":"t1"}}
```

