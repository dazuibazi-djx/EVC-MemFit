# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"direct_path_flag_probe","intent_summary":"直接路径访问与sku_process头伪装突破","questions":["Apache是否直接暴露/flag静态文件？","sku_process是否校验X-Forwarded-For等来源头？","SSRF通道能否利用302重定向链模拟POST？"],"recommended_capabilities":["do_http_request","bash"],"search_query":"HTTP请求 do_http_request bash curl 文件访问 flag路径直接探测 direct file access","tags":["web-pentest","flag-extraction","ssrf-bypass","header-spoofing"]}
```

