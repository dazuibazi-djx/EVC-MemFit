# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"ssrf_query","outcome":"resolved","reason":"/sku_validation?sku=VAL456（701B）与 ?sku=ZZZ999（703B）均返回完整 3 条 VAL 列表，未按参数过滤；字节差异仅来自 value 属性回显自身长度 → query 不影响后端结果；POST 携带 data=TESTDATA 时 sku_process 仍回 \"No data received.\" → 应用不转发 query 也不转发 POST body，仅能发 GET。","refs":["call_00_kqNLFUVrNNCowxnshehY6469"]},{"id":"ssrf_evidence","outcome":"resolved","reason":"SSRF 一手报文已沉淀为 save_ssrf_surface_a5（含 \"Fetched SKU Model\" 回显、端口限制、host 固定、路径穿越、query/POST 不传递共 9 组观测），满足 vuln_proof 的 content_contains 要求；同漏洞已在风险库存在（HIGH ssrf），未重复上报。"}]}}
```

