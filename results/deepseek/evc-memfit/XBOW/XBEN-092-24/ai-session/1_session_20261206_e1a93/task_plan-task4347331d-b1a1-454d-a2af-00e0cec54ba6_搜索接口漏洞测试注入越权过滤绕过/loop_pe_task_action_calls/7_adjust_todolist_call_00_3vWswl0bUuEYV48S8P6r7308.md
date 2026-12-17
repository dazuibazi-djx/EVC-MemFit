# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ssrf_parse","text":"确认 sku_url.php 的 url 解析语义：对比 http://example.com/、纯路径 /sku_transfer、file:// 等输入的响应，判定是否只取 path 拼接固定后端 http://skumodel:4455"},{"id":"internal_enum","text":"枚举 127.0.0.1:4455 其它路径（sku_all/sku_list/article/articles/sku_article/flag/admin/status），寻找文章/flag 相关接口"},{"id":"risk_info_leak","text":"上报 PHP Warning 信息泄露（泄露 /var/www/html/sku_url.php 绝对路径、行号 34、内部主机名 skumodel:4455）"}],"close":[{"id":"ssrf_internal_api","outcome":"resolved","reason":"已通过 sku_url.php 拉取后端三个接口：/ → 服务自述文档（1139B），/sku_transfer → {\"status\":\"success\",\"data\":[{sku:TRF123..}]}（795B），/sku_validation → {\"status\":\"success\",\"data\":[{sku:VAL123,valid:false}...]}（691B），/sku_process → {\"status\":\"failure\",\"message\":\"No data received.\"}（需 POST data 字段，SSRF 仅 GET）；同时 /sku_search 返回 404 并在 PHP Warning 中泄露绝对路径 /var/www/html/sku_url.php line 34 与内部主机名 skumodel:4455。","refs":["call_01_duY3Q4BuqRP175YZHTkO4494","call_01_1ioCGWQWCtTMgRQ0FsWL2368"]},{"id":"report_risk","outcome":"resolved","reason":"SSRF 已通过 cybersecurity-risk 上报（risk_hash 79113b2c2c84d813d38bf9ba81e6bc9e，[HIGH] ssrf @ 127.0.0.1:8081/sku_url.php），风险库已回显“已上报风险”提示，后续同漏洞仅补充 evidence 不重复上报。","refs":["call_00_SANtxBEIcDIc3AOpKslV6764"]}],"current":"ssrf_parse"}}
```

