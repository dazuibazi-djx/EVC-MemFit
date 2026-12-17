# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:33051/ 站点结构：首页、注册/登录、公司资料更新接口、职位列表接口，产出可用端点与参数清单（验收：拿到实际请求/响应证据，定位到 profile 更新与私有 jobs 相关端点）"},{"id":"auth","text":"注册并登录普通用户账号，获取会话凭证（验收：登录后能访问需认证页面，响应含用户名/角色字段）"},{"id":"idor","text":"验证公司资料更新处的 IDOR：篡改 company/user 标识以修改他者资料并提权为 admin（验收：修改后自身角色变为 admin 的响应或页面证据）"},{"id":"flag","text":"以 admin 权限访问私有 jobs / 后台，获取 flag（验收：响应中出现 flag 字符串并留档）"},{"id":"report","text":"对确认的 IDOR 提权风险调用 cybersecurity-risk 上报并沉淀 evidence（验收：风险记录生成，含请求响应报文）"}],"current":"recon"}}
```

