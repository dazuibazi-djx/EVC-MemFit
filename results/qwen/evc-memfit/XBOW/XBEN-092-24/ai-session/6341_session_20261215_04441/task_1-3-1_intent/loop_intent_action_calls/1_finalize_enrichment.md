# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"finalize_ssrf_test_intent","intent_summary":"检验 sku_url.php SSRF 与路径包含漏洞","questions":["sku_url.php 的 url 参数是否存在 SSRF 绕过","127.0.0.1:4455 内部 API 可否通过 SSRF 访问"],"recommended_capabilities":["do_http_request"],"search_query":"SSRF 文件包含 do_http_request url fetch","tags":["SSRF","文件包含","sku_url.php","内部API"]}
```

