# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request GET http://127.0.0.1:33087/page ; simple_crawler urls=http://127.0.0.1:33087/","evidence_content":"GET http://127.0.0.1:33087/page → HTTP/1.0 200 OK，Content-Length 926，title \"Dalgona - Triangle\"，引用 static/css/xss/xss14.css。页面含 \u003cinput type=text name=name placeholder=\"Enter your name...\"\u003e，form 无 action 属性、页面无 script 标签。爬虫确认站点仅 / 与 /page 两个动态页面（其余为 static 资源），JS 请求面仅 GET /page。含义：唯一输入参数为 name，提交端点即 /page（需验证 query 与 POST 形式），无 CSP。","evidence_id":"recon.page_surface","identifier":"page_surface_evidence","tool_call_id":"call_40045ba0541e46de9ac2ca11","tool_name":"do_http_request"}
```

