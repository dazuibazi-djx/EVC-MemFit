# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-1","outcome":"resolved","reason":"已侦察全部可见入口：index/home/about/login/contact；login.php POST username/password（8种SQLi变体均返回 Incorrect）；contact.php POST name/email/message 提交成功；14个常见隐藏路径均 404。攻击面集中在 login 与 contact 表单。","refs":["item_id:525","item_id:530","item_id:535","item_id:564","item_id:582"]}],"current":"todo-2","update":[{"id":"todo-2","text":"测试 login/contact 表单的注入与逻辑漏洞（SQLi 已试 8 种未中，下一步：弱口令爆破、header/UA注入、更广目录探测），获取 flag (验收：拿到 flag 值并有复现证据)"}]}}
```

