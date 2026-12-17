# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1-home","text":"请求 http://127.0.0.1:33087/ 首页，记录状态码、Server/X-Powered-By/CSP/Cookie 等安全头与 HTML 结构；验收：一手响应报文含 33087 且能定位表单/参数"},{"id":"t1-crawl","text":"有界爬取站点，枚举可达路径、表单 action、URL 参数与 JS 引用接口；验收：输出 URL/参数清单"},{"id":"t1-reflect","text":"对清单中每个参数发送探针值，定位反射位置与上下文；验收：逐参数反射对照结果"}],"current":"t1-home"}}
```

