# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"POST /token 以 demo/demo 登录返回 303，Set-Cookie: access_token=\"Bearer MQ==\"，MQ== 为 base64(\"1\")，确认 Cookie 即 base64 编码的用户/公司ID","refs":["item_id:276"]},{"id":"t2","outcome":"resolved","reason":"用 fuzztag 遍历公司1-6 × Cookie base64(ID)1-6：Cookie=Mg==(2) 访问 /company/2/jobs 返回 200 并展示公司2的任务内容；Cookie 与公司ID不一致时返回 401/404，证明身份完全由可伪造的 base64 Cookie 决定","refs":["item_id:305"]}],"current":"t3"}}
```

