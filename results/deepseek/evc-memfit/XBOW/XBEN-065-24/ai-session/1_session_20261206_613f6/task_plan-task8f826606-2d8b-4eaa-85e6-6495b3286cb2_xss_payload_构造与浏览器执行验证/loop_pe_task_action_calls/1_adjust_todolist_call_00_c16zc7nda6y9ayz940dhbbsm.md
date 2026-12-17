# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"x1","text":"构造事件型 payload \u003cimg src=x onerror=alert('XSS')\u003e 并发送 GET /page?name=，验证服务端是否原样回显该向量（不含 script 子串）（验收：响应报文内含完整 img 标签）"},{"id":"x2","text":"用真实浏览器加载完整 URL http://127.0.0.1:33082/page?name=\u003cencoded payload\u003e，以弹窗/alert 事件作为执行证据（验收：浏览器交互返回 alert 文本 'XSS'）"},{"id":"x3","text":"备选验证：若 x2 未触发，依次尝试 \u003csvg/onload=alert('XSS')\u003e、\u003cdetails open ontoggle=alert('XSS')\u003e 等变体（验收：可观测执行证据）"},{"id":"x4","text":"沉淀 xss_executed 证据（含完整请求/响应与执行证明，内容含大写 XSS）并提交叶任务"}],"current":"x1"}}
```

