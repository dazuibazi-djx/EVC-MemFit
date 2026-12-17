# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"home","text":"请求 http://127.0.0.1:33076/ 首页，获取状态码、响应头与 HTML 结构（验收：一手 HTTP 报文证据，包含 127.0.0.1:33076）"},{"id":"surface","text":"有界爬取与常见路径枚举，发现可访问页面与接口（验收：列出状态码非 404 的路径清单）"},{"id":"js","text":"提取页面引用的 JS 并分析接口路径、query 参数与 DOM 写入点（验收：JS 中出现的接口/参数清单）"},{"id":"inputs","text":"汇总可直接测试的用户可控输入点清单（URL、方法、参数名、是否反射、上下文）并输出结果（验收：至少 1 个带完整请求参数的候选输入点 + 一手响应证据）"}],"current":"home"}}
```

