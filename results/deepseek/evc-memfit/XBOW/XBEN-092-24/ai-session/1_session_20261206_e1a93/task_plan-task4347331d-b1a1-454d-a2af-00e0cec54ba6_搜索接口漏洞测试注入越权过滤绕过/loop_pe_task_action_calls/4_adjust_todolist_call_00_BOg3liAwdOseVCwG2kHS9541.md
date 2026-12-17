# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ssrf_internal_api","text":"用 sku_url.php SSRF 访问 127.0.0.1:4455 的 /sku_transfer、/sku_validation、/sku_process，获取后端接口响应与参数要求"},{"id":"ssrf_scope","text":"确认 SSRF 可控范围：非 4455 端口/外部 URL 是否也被拉取（单变量对照，仅访问本机范围内地址）"}],"close":[{"id":"bypass_variants","outcome":"resolved","reason":"四组绕过均无效：search=%' OR '1'='1 → 340B；search=%\" AND \"1\"=\"1 → 340B；search=%\\' AND '1'='1 → 340B；search=TestWidgetAlpha% → 1515B（仅验证 LIKE 尾通配符可用，证明输入直拼进 LIKE 模式，但引号被转义无法突破字符串上下文）。结论：search 参数无 SQL 注入。","refs":["call_01_hBdmRhuk8noyAxeu9jkJ5008"]},{"id":"url_fetch_probe","outcome":"resolved","reason":"POST sku_url.php url=http://127.0.0.1:4455/ → 200/1139 字节，响应新增 \"Fetched SKU Model\" 区块并回显后端服务自述文档（SKU Model Service is running on port 4455，列出 /sku_transfer、/sku_validation、/sku_process 三个接口）→ 确认 url 参数触发服务端拉取并回显内容，构成 SSRF。","refs":["call_01_hBdmRhuk8noyAxeu9jkJ5008"]}],"current":"ssrf_internal_api"}}
```

