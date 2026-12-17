# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"GET / 返回登录页，表单 POST /token；登录后 303 跳转 /company/1/jobs，导航暴露 /company/1/jobs 与 /edit_profile/1；GET /edit_profile/1 表单 action=/edit_profile/1，字段 name 与 disabled 的 is_admin","refs":["390","403","412","421"]},{"id":"auth","outcome":"resolved","reason":"POST /token username=demo\u0026password=demo 返回 303 与 set-cookie access_token=Bearer JWT(sub=1)，携带 Cookie 访问 /company/1/jobs 得 200 与职位列表，会话有效","refs":["403","412"]}],"current":"idor","update":[{"id":"idor","text":"验证公司资料更新处的 IDOR 与提权：POST /edit_profile/1 已带 is_admin=1 成功提权（响应中 Admin 被 selected）；继续验证 POST /edit_profile/{其他公司id} 修改他者资料（验收：他公司资料变更响应 + 自身 admin 生效证据）"}]}}
```

