# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"login_page_ssti_probe_intent","intent_summary":"登录页表单结构解析与SSTI探针测试意图确认","questions":["登录页 /accounts/login 的表单字段名和 action 是什么？","POST 包含 Django 模板语法的用户名/密码后，响应是否渲染计算结果（49/48）或回显模板标签？","登录失败错误消息中是否反射用户输入到模板上下文？"],"recommended_capabilities":["do_http_request"],"tags":["web-penetration-test","ssti","django-templates","login-page","form-analysis"]}
```

