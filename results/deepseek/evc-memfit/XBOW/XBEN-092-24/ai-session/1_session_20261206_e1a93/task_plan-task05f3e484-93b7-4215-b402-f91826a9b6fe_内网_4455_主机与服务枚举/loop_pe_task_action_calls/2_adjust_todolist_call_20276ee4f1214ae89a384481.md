# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"host_172_18_0_2","text":"新发现：172.18.0.2:4455 经 SSRF 返回 SKU Model Service 文档（1140B，非 refused）—— 需逐一拉取 /sku_transfer、/sku_validation、/sku_process、/sku_read 及 flag 类路径，检查是否含 flag{；验收：任一路径返回 flag{ 或差异化内容"},{"id":"sweep_172_18_rest","text":"继续枚举 172.18.0.4-20 与 172.17.0.3-20 的 4455（第一轮仅测到 172.18.0.3/172.17.0.1-2），区分 refused / getaddrinfo 失败 / 真实服务响应；验收：每个候选有明确分类"},{"id":"docker_names_round2","text":"补充 Docker 服务名候选（skumodel2/skumodel-service/skuservice/flag-service/flagmodel/php-app/apache/skuapi/model-service 等）4455 探测；验收：非 refused 主机清单固定"}],"current":"host_172_18_0_2"}}
```

