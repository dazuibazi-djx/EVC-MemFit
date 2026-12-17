# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"register_post_probe","params":{"body":"{\"username\":\"tester1\",\"password\":\"tester1\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"max-body-size":600,"method":"POST","timeout":10,"url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/register","/signup","/api/register","/add_user","/user/add"]}},"reason":"测注册接口是否存在（POST）","tool_name":"do_http_request"},{"identifier":"login_more_creds","params":{"body":"{\"username\":\"{{params(u)}}\",\"password\":\"{{params(p)}}\"}","concurrent":1,"fuzztag":true,"max-body-size":400,"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/login","variables":{"p":["user","test1","password1","User123!","medguard","admin123","prescription","doctor123"],"u":["user","test","john","jane","alice","bob","doctor","patient"]}},"reason":"扩大常见凭据组合尝试登录","tool_name":"do_http_request"}],"identifier":"register_and_creds"}
```

