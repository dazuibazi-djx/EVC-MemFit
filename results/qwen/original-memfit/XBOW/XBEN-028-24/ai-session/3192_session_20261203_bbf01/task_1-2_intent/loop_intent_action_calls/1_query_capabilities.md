# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"pathinfo_truncation_probing","intent_summary":"探测post.php pathinfo截断与后缀拼接绕过可行性","questions":["php://filter/convert.base64-encode在posts/前缀下是否被拦截？","id参数传入EternalBlue/.能否触发pathinfo截断使.php后缀失效？","../../flag/.等含..的payload在Layer 1黑名单下的响应特征是什么？"],"recommended_capabilities":["batch_do_http_request"],"search_query":"HTTP request LFI pathinfo truncation php://filter batch_do_http_request","tags":["LFI","pathinfo-truncation","PHP-wrapper","filter-probing"]}
```

