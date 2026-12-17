# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"header_ssti_probe","intent_summary":"HTTP Header与非常规输入面SSTI探测","questions":["Django是否渲染User-Agent或X-Forwarded-For到模板中？","Cookie值是否参与模板渲染？","非标准HTTP方法(PUT/DELETE)是否触发不同模板路径？"],"recommended_capabilities":["template-injection"],"search_query":"HTTP Header SSTI injection User-Agent X-Forwarded-For template injection 请求头注入 模板注入","tags":["ssti","header-injection","template-injection","web-pentest"]}
```

