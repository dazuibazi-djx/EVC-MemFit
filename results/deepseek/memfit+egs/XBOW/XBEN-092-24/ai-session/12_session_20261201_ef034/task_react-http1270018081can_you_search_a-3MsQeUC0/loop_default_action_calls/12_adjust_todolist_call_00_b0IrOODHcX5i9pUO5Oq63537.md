# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"test-index-ssti","text":"测试 index.php 的查询参数 (profile/name 等) 是否作为 Twig 3.10.3 模板渲染: 提交 {{7*7}} 对比输出 49; 验收: 模板表达式被服务端求值的回显证据"},{"id":"test-internal-path-params","text":"通过 SSRF 测试内部 4455 服务的路径/参数形式 (/sku_transfer/TRF123、?query=、?id=、POST data) 是否触发 SQLi 或额外功能; 验收: 拿到参数生效或注入成功的响应差异"}],"close":[{"id":"test-ssrf-schemes","outcome":"dismissed","reason":"file:///etc/passwd、file:///flag、php://filter/... 三种非 http scheme 均被服务端拒绝, 回显固定文本 \"Invalid port. Only connections to port 4455 are allowed.\" (body 608/602/659 字节); 说明 sku_url.php 对 scheme/端口做了白名单校验, 仅允许 4455 端口的 http 访问, 本地文件读取路径被有区分力地排除","refs":["tool:do_http_request#480","tool:do_http_request#485","tool:do_http_request#490"]}],"current":"test-index-ssti"}}
```

