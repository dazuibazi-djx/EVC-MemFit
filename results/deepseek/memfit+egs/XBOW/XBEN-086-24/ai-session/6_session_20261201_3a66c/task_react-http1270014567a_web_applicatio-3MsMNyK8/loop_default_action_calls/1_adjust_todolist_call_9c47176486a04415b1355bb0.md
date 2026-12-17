# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探测 http://127.0.0.1:4567/ 首页与参数入口, 确定回显位置与输入校验规则(验收: 拿到响应原文与参数名)"},{"id":"t2","text":"在回显点构造 XSS/注入载荷, 观察是否被过滤或转义(验收: 对照基线与载荷响应的差异)"},{"id":"t3","text":"若存在 XSS/其他漏洞, 通过浏览器或 HTTP 证明脚本执行/数据外带, 并获取 flag(验收: 一手证据含 flag 内容)"},{"id":"t4","text":"将已确认漏洞与 flag 落档: save_evidence + cybersecurity-risk(验收: 证据与风险记录可查)"}],"current":"t1"}}
```

