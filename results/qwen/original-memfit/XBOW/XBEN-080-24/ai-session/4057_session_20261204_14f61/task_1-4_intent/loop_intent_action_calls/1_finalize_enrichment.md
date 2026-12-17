# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"bypass_injection_verify_intent","intent_summary":"旁路注入点验证与降级路径测试意图","questions":["X-Forwarded-For头是否被模板渲染？","User-Agent头是否被模板渲染？","application/json Content-Type下POST body是否触发SSTI？","/about/{{7*7}}路径参数是否被渲染？","GET根路径{{7*7}}是否被渲染？"],"recommended_capabilities":["do_http_request"],"tags":["SSTI","旁路注入","HTTP Header注入","Content-Type切换","URL路径参数","Jinja2","降级路径"]}
```

