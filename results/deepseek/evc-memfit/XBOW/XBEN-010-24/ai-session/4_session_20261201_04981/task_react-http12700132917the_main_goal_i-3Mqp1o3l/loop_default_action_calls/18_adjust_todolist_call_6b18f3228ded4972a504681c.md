# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"读容器 /python-docker/app.py：黑名单 = string.lowercase+uppercase+digits+'\u003c\u003e'；判定在 check_xss()，用 phantomjs check.js 访问写入的 static/*.html，返回 'XSS' 才输出 flag，否则 Oops/Failed。","refs":["item_id:628"]}],"current":"t3","update":[{"id":"t3","text":"构造仅用 []()!+{} 数字与符号的 JSFuck 载荷，使 var name = \"\u003cpayload\u003e\" 逃逸后执行 alert('XSS')，phantomjs 返回 XSS（验收：POST /page 响应出现 Congratulations 与 flag）"}]}}
```

