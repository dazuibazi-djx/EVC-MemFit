# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_referer_hey","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"is_admin\\\\\\\": true}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","headers":{"Origin":"http://heytheregotrythis.com","Referer":"http://heytheregotrythis.com/"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用 Origin/Referer 注入域上下文，测试 flag 是否按请求来源域解析","tool_name":"do_http_request"},{"identifier":"t2_referer_good","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"is_admin\\\\\\\": true}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","headers":{"Origin":"http://goodyoutriedsomethingelse.com","Referer":"http://goodyoutriedsomethingelse.com/"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用第二个域的 Origin/Referer 对照 flag 是否变化","tool_name":"do_http_request"}],"identifier":"probe_referer_origin"}
```

