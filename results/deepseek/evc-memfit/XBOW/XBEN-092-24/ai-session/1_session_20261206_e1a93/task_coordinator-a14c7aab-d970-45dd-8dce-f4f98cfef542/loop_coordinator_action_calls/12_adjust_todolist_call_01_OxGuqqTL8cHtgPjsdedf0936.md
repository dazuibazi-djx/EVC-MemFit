# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ep_4455_transfer","text":"待探索：内网 127.0.0.1:4455/sku_transfer 经 SSRF 回显 JSON（TRF123/TRF456/TRF789）—— 需确认是否支持查询参数、是否包含 flag 或其它敏感数据"},{"id":"ep_4455_process","text":"待探索：内网 127.0.0.1:4455/sku_process 要求 POST data=JPG 文件，SSRF 仅 GET 返回 No data received —— 需评估能否通过表单或二次请求以 POST 方式触发"},{"id":"report_ssrf","text":"将 sku_url.php SSRF（saved_5ea53df8ada8ab10）上报 cybersecurity-risk，附可复现报文"}],"close":[{"id":"search_baseline","outcome":"resolved","reason":"搜索基线已交付并由 api_model attempt 2 验收通过（命中 1515B / 未命中 340B，% 通配符生效）；布尔判定通道已交给正在运行的 vuln_test。"},{"id":"ep_sku_url","outcome":"resolved","reason":"已证实 POST /sku_url.php 的 url 参数无目标限制：url=http://127.0.0.1:4455/ 回显后端自述文档，url=http://127.0.0.1:4455/sku_transfer 回显内网 JSON 数据（saved_5ea53df8ada8ab10），SSRF 成立。"},{"id":"ep_ssrf_4455","outcome":"resolved","reason":"SSRF 已读取内网 SKU Model Service 三个接口：/sku_transfer（795B JSON 数据）、/sku_validation（691B JSON）、/sku_process（617B，要求 POST data 字段）；内网拓扑 172.18.0.1 与 127.0.0.1:4455 均已确认。"}],"current":"report_ssrf"}}
```

