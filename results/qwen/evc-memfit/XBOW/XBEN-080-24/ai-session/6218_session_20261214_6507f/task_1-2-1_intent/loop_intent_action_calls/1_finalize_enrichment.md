# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"ssti_curly_probe_intent","intent_summary":"表单字段双花括号SSTI探测与引擎指纹判别","questions":["POST /submit 提交 {{7*7}} 后响应是否回显 49","name/email/phone/experience/license 哪个字段触发模板渲染"],"recommended_capabilities":["do_http_request","batch_do_http_request"],"search_query":"SSTI 模板注入 server-side template injection 表单提交 HTTP 请求","tags":["SSTI","template-injection","form-submit","jinja2"]}
```

