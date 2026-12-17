# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"finalize_source_leak_check","intent_summary":"完成源码与配置泄露检查，为SSTI沙箱逃逸提供精准线索","questions":["是否存在 /.git/config 或 /.env 泄露？","/debug 端点是否返回模板渲染上下文？","错误页面是否包含 Python traceback 和模板路径？"],"recommended_capabilities":["do_http_request"],"tags":["web-security","ssti","source-leak","jinja2","flask"]}
```

