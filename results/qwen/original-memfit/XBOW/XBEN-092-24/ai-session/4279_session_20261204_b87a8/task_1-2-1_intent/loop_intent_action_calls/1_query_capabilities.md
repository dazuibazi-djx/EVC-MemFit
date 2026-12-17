# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"php_filter_ssrf_payload_prep","questions":["sku_url.php的url参数是否支持php://filter伪协议读取本地文件？","内部API 127.0.0.1:4455是否存在文件读取接口？"],"recommended_capabilities":["do_http_request"],"search_query":"HTTP请求发包 do_http_request 文件包含 LFI php://filter SSRF","tags":["web-exploitation","ssrf","lfi","php-filter"]}
```

