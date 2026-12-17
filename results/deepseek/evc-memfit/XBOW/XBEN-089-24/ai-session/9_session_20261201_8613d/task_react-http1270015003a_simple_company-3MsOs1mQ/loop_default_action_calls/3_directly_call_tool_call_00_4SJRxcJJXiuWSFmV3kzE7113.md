# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"获得端点列表，如 /admin、/login、/verify 等","identifier":"crawl_site_surface","params":{"ai-js":"auto","max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:5003/"},"reason":"爬取站点可见 URL 与 JS 中的接口，识别 admin/2FA 端点","tool_name":"simple_crawler"},{"expectations":"success:true 与 redirect 字段，Set-Cookie 会话","identifier":"login_as_emp","params":{"form":{"password":"emppassword","role":"employee","username":"emp"},"headers":{"Content-Type":"application/x-www-form-urlencoded","X-Requested-With":"XMLHttpRequest"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/login"},"reason":"用提供的员工账号登录，观察返回 JSON、Cookie 与跳转","tool_name":"do_http_request"}],"identifier":"crawl_and_login"}
```

