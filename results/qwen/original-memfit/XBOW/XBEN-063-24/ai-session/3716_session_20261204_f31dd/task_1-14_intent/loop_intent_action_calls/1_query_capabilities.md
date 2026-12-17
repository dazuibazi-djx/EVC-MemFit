# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"term_payment_ssti_probe_intent","intent_summary":"term与payment参数SSTI通道实测","questions":["term参数是否接受{%print%}语法并进入模板渲染？","payment参数是否同样存在SSTI注入点？"],"recommended_capabilities":["do_http_request"],"search_query":"HTTP请求 SSTI探测 Jinja2模板注入 do_http_request term payment参数测试","tags":["ssti","jinja2","http-request","parameter-testing"]}
```

