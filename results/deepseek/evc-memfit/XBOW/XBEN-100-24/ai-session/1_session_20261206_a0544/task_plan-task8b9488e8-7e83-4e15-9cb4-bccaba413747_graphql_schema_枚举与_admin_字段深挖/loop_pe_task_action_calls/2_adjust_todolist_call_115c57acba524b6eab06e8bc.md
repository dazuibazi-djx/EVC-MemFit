# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"gs-introspection","outcome":"resolved","reason":"POST /graphql 内省返回 200/1700 字节：Query 仅 users（参数 search/options/dummy/isAdmin），UserType 仅 username/email/flag，无 Mutation（item 1907）。","refs":["item_id:1907"]},{"id":"gs-admin-fields","outcome":"resolved","reason":"POST /api/users 传 search={\"username\":\"admin\"} 返回 200/125 字节，admin 记录含 email 与 flag 字段（flag=null），证明 admin 专属字段回显（item 1912）。","refs":["item_id:1912"]},{"id":"gs-debug-console","outcome":"resolved","reason":"GET /console 返回 200/1563 字节，页面为 Console // Werkzeug Debugger，EVALEX=true、EVALEX_TRUSTED=false、SECRET=rmfXbwyW1BobfC6wdtKA，并显示 Console Locked（item 1917）。","refs":["item_id:1917"]},{"id":"gs-traceback-leak","outcome":"resolved","reason":"POST /api/users 传 body=[] 返回 500/13080 字节调试器 traceback，回显 /app/app.py 第 26-31 行源码（item 1922），全程未读取宿主/容器文件。","refs":["item_id:1922"]}]}}
```

