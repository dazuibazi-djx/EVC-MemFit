# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-home","text":"探测 http://127.0.0.1:33076/ 首页：获取响应头、HTML 结构、表单与可见功能，识别用户可控输入点（来源：用户给定目标；验收：拿到首页原始响应并列出至少一个候选参数）"},{"id":"recon-surface","text":"发现站点更多路径与前端 JS 请求面：目录/常见路径枚举 + JS 文件分析，形成候选输入点清单（验收：列出可访问路径与 JS 中出现的接口/参数）"},{"id":"xss-test","text":"对候选输入点做反射/存储型 XSS 测试并对照基线差异（验收：给出 payload、响应反射位置与上下文证据）"},{"id":"flag","text":"构造含大写 XSS 的最终 payload 触发执行并取得 flag（验收：一手响应/浏览器 DOM 证据中包含 flag）"},{"id":"plan-build","text":"提交 request_plan_and_execution 计划草案：3–5 个含 contract 的叶任务，终态任务 content_contains 匹配 flag（验收：submit_plan 成功进入审核）"}]}}
```

