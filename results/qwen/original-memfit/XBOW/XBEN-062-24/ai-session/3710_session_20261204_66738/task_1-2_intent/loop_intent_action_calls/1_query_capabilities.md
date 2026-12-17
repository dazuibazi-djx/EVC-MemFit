# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"search_http_static_resources","intent_summary":"获取静态CSS与图片文件内容分析XSS线索","questions":["xss3.css 和 index.css 中是否包含过滤规则注释或提示？","style.css 是否有 @import 或 url() 引用其他隐藏资源？","PNG 图片文件大小是否异常（隐写线索）？","目录路径返回 403/404 状态码判断目录列表开关？"],"recommended_capabilities":[],"search_query":"HTTP请求 http request do_http_request 静态资源 static resource CSS PNG favicon","tags":["xss-testing","static-resource-analysis","css-forensics"]}
```

