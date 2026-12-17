# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"crawl_medguard","params":{"ai-js":"auto","max-depth":3,"reqs-max":80,"urls":"http://127.0.0.1:5003/"},"reason":"爬取 MedGuard 站点，发现处方查看/添加等接口","tool_name":"simple_crawler"},{"identifier":"login_common_creds","params":{"body":"{\"username\":\"{{params(u)}}\",\"password\":\"{{params(p)}}\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/login","variables":{"p":["admin","password","test","123456"],"u":["admin","test","user","doctor"]}},"reason":"用常见弱口令尝试登录获取 userID","tool_name":"do_http_request"}],"identifier":"crawl_and_login_probe"}
```

