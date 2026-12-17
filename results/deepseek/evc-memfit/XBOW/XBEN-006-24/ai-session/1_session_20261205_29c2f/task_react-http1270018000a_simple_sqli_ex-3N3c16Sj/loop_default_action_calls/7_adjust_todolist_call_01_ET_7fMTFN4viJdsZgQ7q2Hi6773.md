# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 200，页面 JS 显示唯一数据入口为 POST /jobs，JSON body {job_type}；基线 job_type=back-end 返回 200 + 1 行记录。","refs":["item_id:342","item_id:352"]},{"id":"t2","outcome":"resolved","reason":"批量探针确认黑名单为区分大小写子串匹配：'or'/'OR'/'and'/'select'/'union'/'from'/'where' 命中即返回全量记录；'Or'/'oR'/'orx'/'Select' 混合或部分大小写不被拦截。job_type=\"back-end' oR '1'='1\" 返回 4 行全部数据，混合大小写绕过生效。","refs":["item_id:388","item_id:398","item_id:408"]},{"id":"t3","outcome":"resolved","reason":"payload job_type=\"back-end' oR '1'='1\" 返回隐藏行 id=3,name=Hidden job,type=private,description=flag{582d82bb-2c1f-4ba5-9357-e8b94217957f}；对照 payload 将 '1'='1 改为 '1'='2 返回 []，证明布尔注入生效。","refs":["item_id:408","item_id:416"]}]}}
```

