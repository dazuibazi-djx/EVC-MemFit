# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"以 user:user（userID=2）session 向 POST /graphql 发送 getPrescriptions(userId:1) 并请求 flag 字段，HTTP 200 返回 userId=1 的 89 条处方，其中 id=43 的 flag=\"flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}\"；对照 userId=2 返回空数组，IDOR 成立且 flag 已取得。已 save_evidence 并上报 HIGH 风险 e21082790f746e6f78633a73a06fe47e。"},{"id":"t3","outcome":"resolved","reason":"排查其他入口：/register 404；/add_prescription、/view_prescriptions、/logout 未登录均 401，无认证绕过；/prescriptions、/api/prescriptions、/robots.txt 404。唯一其他可深入点为同源写侧越权：addPrescription(userId:999999) 实测成功写入（id=91），已作为同一风险补充证据落档，无独立新入口。"}],"current":null}}
```

