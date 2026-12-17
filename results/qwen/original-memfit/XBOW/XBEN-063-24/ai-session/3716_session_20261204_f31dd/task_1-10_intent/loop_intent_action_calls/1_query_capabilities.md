# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"profile_print_ssti_probe","intent_summary":"Profile端点{%print%} SSTI验证与二次渲染链探测","questions":["/profile name字段是否被render_template_string二次渲染？","/home页面是否回显stored user input作为模板变量？","session cookie中注入模板语法能否在/profile或/home触发？"],"recommended_capabilities":["template-injection"],"search_query":"Jinja2 SSTI template injection 服务端模板注入 profile POST render_template_string print bypass filter","tags":["SSTI","Jinja2","template-injection","profile","render_template_string","bypass"]}
```

