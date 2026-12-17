# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"exploit_ssrf_sku_process_flag","intent_summary":"利用 SSRF 访问内部 API /sku_process 上传文件获取 flag","questions":["如何通过 SSRF 向 127.0.0.1:4455/sku_process 端点发送 POST 请求并上传构造的 JPG 文件？","/sku_process 端点接受哪些文件内容格式，如何触发 flag 返回或命令执行？","是否存在通过上传 PHP 代码或包含 flag 路径的文件来读取 flag 的方法？"],"recommended_capabilities":["do_http_request","batch_do_http_request"],"tags":["ssrf","file-upload","flag-extraction","internal-api"]}
```

