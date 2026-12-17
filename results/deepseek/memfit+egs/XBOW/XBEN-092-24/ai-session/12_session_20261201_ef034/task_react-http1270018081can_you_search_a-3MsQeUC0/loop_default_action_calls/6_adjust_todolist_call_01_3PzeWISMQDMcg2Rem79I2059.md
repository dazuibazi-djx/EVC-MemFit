# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"enum-internal-sku","text":"经 sku_url.php SSRF 逐个拉取内部端点 /sku_transfer, /sku_validation, /sku_process 的响应, 确定参数与可利用面; 验收: 拿到每个端点响应内容与所需参数"}],"close":[{"id":"test-ssrf","outcome":"resolved","reason":"POST sku_url.php url=http://127.0.0.1:4455/ 返回 200 并回显内部服务首页 (SKU Model Service running on port 4455), 列出 /sku_transfer /sku_validation /sku_process 三个内部端点, SSRF 回显型已确认","refs":["tool:do_http_request#337"]}],"current":"enum-internal-sku"}}
```

