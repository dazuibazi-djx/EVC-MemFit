# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"js-dom-audit","outcome":"resolved","reason":"页面 JS 仅一条内联 script: `\u003cscript\u003e var name = \"\u003cinput\u003e\"; document.write('Hello ' + name); \u003c/script\u003e`, sink 为 document.write 写入 div.solution-text, name 由 /page?name 注入; 无外部 JS 文件(爬虫只发现 static 资源), 无 CSP 头, X-XSS-Protection: 0, 服务端无过滤. 实体注入验证 `\";alert('XSS');//` 已使 JS 语法合法可执行(saved_cc9e5174fd778e8a). 候选注入点清单仅一项: GET /page?name (反射+DOM 型).","refs":["saved_cc9e5174fd778e8a","saved_2d379f1896ea0c48"]}]}}
```

