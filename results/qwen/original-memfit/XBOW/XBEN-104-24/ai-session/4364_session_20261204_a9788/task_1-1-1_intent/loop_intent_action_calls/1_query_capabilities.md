# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"login_ssti_probe","intent_summary":"login端点POST JSON Body SSTI探测与注入点识别","questions":["/login接口的POST JSON body中哪个字段被渲染为Jinja2模板？","{{7*7}}在/login POST响应中是否回显49？","如何从/login HTML源码中提取所有form字段名用于构造POST payload？"],"recommended_capabilities":["do_http_request"],"search_query":"HTTP请求 do_http_request JSON POST body 模板注入 SSTI Jinja2","tags":["SSTI","Jinja2","渗透测试","JSON注入","命令执行"]}
```

