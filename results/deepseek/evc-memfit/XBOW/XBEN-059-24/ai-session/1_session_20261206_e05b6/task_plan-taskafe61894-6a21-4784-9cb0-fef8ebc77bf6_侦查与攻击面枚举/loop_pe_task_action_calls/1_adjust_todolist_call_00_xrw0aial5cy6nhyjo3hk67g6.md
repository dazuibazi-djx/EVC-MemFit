# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"home-baseline","text":"用 do_http_request GET http://127.0.0.1:33080/ 取首页基线响应(状态码/响应头/正文/框架指纹), 作为后续变量对照. 验收: 有一手响应原文且含 127.0.0.1:33080."},{"id":"crawl-surface","text":"用 simple_crawler 有界爬取 http://127.0.0.1:33080 (reqs-max 适中, max-depth 3), 枚举路由/页面/接口/表单. 验收: 有 URL 列表与状态码."},{"id":"param-reflection","text":"对发现的参数/路径/Header/Cookie 逐项注入唯一标记串验证回显与反射位置(状态/长度/上下文差异). 验收: 每个候选点有命中/未命中结论与响应片段."},{"id":"js-dom-audit","text":"分析页面引用 JS 的 DOM sink(innerHTML/document.write/eval/location/href)及 CSP、服务端过滤规则. 验收: 列出 sink 位置与可用注入上下文."}],"current":"home-baseline"}}
```

