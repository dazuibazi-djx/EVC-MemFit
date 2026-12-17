# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"test-ssrf","text":"测试 sku_url.php 的 url 参数是否服务端代理: 提交 http://127.0.0.1:4455/ 及 file:// / dict:// 等 scheme, 观察回显; 验收: 拿到内部 API 响应内容或回显差异证据"},{"id":"test-twig","text":"测试页面/模型渲染是否存在 Twig 3.10.3 SSTI (Sandbox 是否可绕过): 提交 {{7*7}} 类模板并对比输出; 验收: 模板表达式被求值存在回显证据"},{"id":"test-search-sqli","text":"对 sku_search.php 的 search 字段做 SQLi 验证: 基线 vs ' OR '1'='1 等载荷对比响应; 验收: 拿到注入生效或失败的区分性证据"}],"close":[{"id":"recon-crawl","outcome":"resolved","reason":"四页均 200 并拿到表单字段: sku_search.php POST 字段 search; sku_add.php POST 字段 sku/name/description; sku_url.php POST 字段 url 且页面泄露 \"Your IP address: 172.18.0.1\" 与 \"SKU model API: 127.0.0.1:4455\" (服务端代理提示 SSRF); sku_system.php 当前列表为空","refs":["tool:do_http_request#307","tool:do_http_request#312","tool:do_http_request#317","tool:do_http_request#322"]}],"current":"test-ssrf"}}
```

