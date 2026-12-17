# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"query_ssti_headers_meta","intent_summary":"探测HTTP Header与META变量中的SSTI注入面","questions":["Django模板中request.META是否被渲染进JS上下文？","X-Forwarded-For等HTTP头能否触发SSTI求值？"],"recommended_capabilities":["template-injection","do_http_request"],"search_query":"SSTI Django template injection header META request.META HTTP Header 渗透测试","tags":["ssti","header-injection","django","template-injection"]}
```

