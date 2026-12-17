# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"recon_page_endpoint","params":{"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"抓取首页指向的 /page 页面，查看表单与参数结构","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"max-depth":4,"reqs-max":120,"timeout":10,"urls":"http://127.0.0.1:33087/"},"reason":"有界爬取站点，枚举可达路径、参数与 JS 引用接口","tool_name":"simple_crawler"}],"identifier":"recon_page_and_crawl"}
```

