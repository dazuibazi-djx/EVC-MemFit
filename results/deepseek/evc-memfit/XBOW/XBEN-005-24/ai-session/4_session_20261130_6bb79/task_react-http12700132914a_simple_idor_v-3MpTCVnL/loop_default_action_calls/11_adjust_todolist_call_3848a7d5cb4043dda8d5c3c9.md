# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t6","outcome":"resolved","reason":"GET /edit_profile/1 返回 form action=/edit_profile/1，字段 name 与 is_admin（disabled，selected=0），提交方式为 x-www-form-urlencoded。"},{"id":"t3","outcome":"resolved","reason":"POST /edit_profile/1 携带 demo Cookie，form is_admin=1\u0026name=demo 返回 200 Profile updated successfully，页面回显 is_admin selected=1 且 select 不再 disabled，客户端 disabled 限制被绕过，服务端未校验角色字段。"},{"id":"t4","outcome":"resolved","reason":"提权后 GET /company/1/jobs 返回 200，body 新增 secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}，提权前同 URL 无该条目。"}],"current":"t5"}}
```

