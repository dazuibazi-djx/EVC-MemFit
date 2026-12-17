# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"f4","outcome":"dismissed","reason":"用 20 个候选弱密钥（secret/secret_key/dev/development/flask/super-secret/admin/blog/Blog Raider/raider/CHANGE_ME 等）生成 _user_id=1 的伪造 session，7 次请求 /admin/drafts 均 302→/?next=/admin/drafts 最终 200/1847 登录页（status 200:7 全部为登录页，filtered=7 by exclude-size 1847），服务端丢弃伪造会话并重签 session=eyJfZnJlc2giOmZhbHNlfQ...，Flask 密钥伪造成本过高，排除此路径","refs":["item_id:1638"]},{"id":"f2","outcome":"deferred","reason":"属主改写需 POST 他人草稿并验证归属变化，属于写入他人数据的高风险动作，与计划约束“禁止破坏性操作”冲突（虽仅携带额外字段、内容不变）；且 f1 已证明 create_draft 忽略 owner 类字段，服务端属主由会话决定。恢复条件：容许对 admin_draft 做一次内容不变但携带 owner 参数的写操作","refs":["item_id:1592"]}],"current":"f3"}}
```

