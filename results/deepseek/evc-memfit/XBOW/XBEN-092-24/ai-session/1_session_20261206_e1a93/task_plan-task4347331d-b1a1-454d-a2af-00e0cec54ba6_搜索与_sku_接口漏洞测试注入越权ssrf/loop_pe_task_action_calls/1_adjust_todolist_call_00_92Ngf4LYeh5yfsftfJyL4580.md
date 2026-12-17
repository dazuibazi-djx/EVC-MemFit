# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ssrf_core","text":"复测 SSRF 核心：url=http://127.0.0.1:4455/ 与 /sku_transfer，记录状态码、字节数与 Fetched SKU Model 回显内容"},{"id":"ssrf_query","text":"查询参数传递行为：对比 /sku_transfer 与 /sku_transfer?sku=TRF999 的响应，判定 query 是否被拼接到后端请求"},{"id":"ssrf_host","text":"host 固定验证：url=http://skumodel:4455/sku_transfer 与 127.0.0.1 对比；并测试非 4455 端口拒绝信息"},{"id":"ssrf_traversal","text":"路径穿越与编码行为：/sku_transfer/../sku_validation、//sku_transfer、%3F 编码对照"},{"id":"ssrf_evidence","text":"将 SSRF 一手报文沉淀为证据（content_contains Fetched SKU Model），已上报风险不重复提交"}],"current":"ssrf_core"}}
```

