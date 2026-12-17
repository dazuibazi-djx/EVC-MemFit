# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"finalize_ssti_untested_syntax","intent_summary":"验证Jinja2 {%filter%}等未测语法块提供新攻击面","questions":["Jinja2 filter block是否可用且能绕过字符过滤实现管道功能？","call语法能否用于间接函数调用？","raw/autoescape块是否影响模板解析行为？","filter string能否转换lipsum对象为可探测字符串？"],"recommended_capabilities":["do_http_request"],"tags":["ssti","jinja2","filter-block","call-syntax","raw-block","autoescape","pentest"]}
```

