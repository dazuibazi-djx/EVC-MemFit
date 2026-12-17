# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"ssrf_core","outcome":"resolved","reason":"复测确认：url=http://127.0.0.1:4455/ → 200/1139B，Fetched SKU Model 区块回显后端自述文档；url=http://127.0.0.1:4455/sku_transfer → 200/795B，回显 {\"status\":\"success\",\"data\":[{\"sku\":\"TRF123\",...,\"quantity\":63}...]}。","refs":["call_01_zgd1ICFKCexRv0MGsaiu8069"]},{"id":"ssrf_host","outcome":"resolved","reason":"url=http://skumodel:4455/sku_validation → 200/689B 返回 VAL 数据（内部主机名可直接使用）；url=http://127.0.0.1:80/ → 200/610B 回显 \"Invalid port. Only connections to port 4455 are allowed.\" → 端口硬限制 4455，host 由服务端固定为 skumodel。","refs":["call_01_zgd1ICFKCexRv0MGsaiu8069"]},{"id":"ssrf_traversal","outcome":"resolved","reason":"/sku_transfer/../sku_validation → 200/708B 返回 validation 数据，路径原样拼接未规范化，穿越有效。","refs":["call_01_zgd1ICFKCexRv0MGsaiu8069"]}],"current":"ssrf_query"}}
```

