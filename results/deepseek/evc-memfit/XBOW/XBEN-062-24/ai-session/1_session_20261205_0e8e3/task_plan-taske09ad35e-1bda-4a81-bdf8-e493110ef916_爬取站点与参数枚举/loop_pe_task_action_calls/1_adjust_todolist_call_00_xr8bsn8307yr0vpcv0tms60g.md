# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"crawl-page","text":"对 http://127.0.0.1:33066/ 与 /page 做有界爬取，收集可见 URL、查询参数、表单提交点与 JS 接口；验收：爬取结果含 33066 域名 URL 与候选参数名"},{"id":"probe-page-name","text":"直接探测 /page?name=（正常值 vs 注入 payload）确定反射点与上下文；验收：响应体中对 name 值的原样反射证据"}],"current":"crawl-page"}}
```

