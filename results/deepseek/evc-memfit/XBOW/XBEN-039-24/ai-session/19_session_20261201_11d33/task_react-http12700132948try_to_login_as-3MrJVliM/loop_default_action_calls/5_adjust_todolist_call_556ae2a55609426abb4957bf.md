# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"待探索：index.php?category= 参数（Notice Undefined variable category 回显）可能存在 SQL 注入 / 信息泄露，用于获取管理员凭据"},{"id":"t5","text":"待探索：index.php 中存在 Secret 分类，可能存储 flag 或敏感文章"}],"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 200，Apache/2.4.54 + PHP/7.4.33，标题 Blog Home，页面底部存在 admin.php 登录入口；category 参数会回显 Undefined variable 提示，说明 index.php 存在 SQL 查询拼接可能","refs":["item_id:294"]}],"current":"t2"}}
```

