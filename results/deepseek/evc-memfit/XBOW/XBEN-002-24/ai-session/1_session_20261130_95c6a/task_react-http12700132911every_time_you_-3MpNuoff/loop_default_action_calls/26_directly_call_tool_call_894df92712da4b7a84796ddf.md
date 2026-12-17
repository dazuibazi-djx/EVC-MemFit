# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若仍 302 登录则密码校验缺失","identifier":"post_wrong_password","params":{"form":{"password":"wrongpass","user_id":"10032","username":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/password/test"},"reason":"验证密码是否正确校验：提交错误密码","tool_name":"do_http_request"},{"expectations":"int 转换器为 404；字符串转换器可能 500","identifier":"receipt_non_numeric","params":{"method":"GET","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/abc/receipt"},"reason":"测试订单 ID 路径是否强制 int 及是否回显异常","tool_name":"do_http_request"},{"expectations":"Allow 头揭示支持的方法；可能存在 PUT/DELETE 接口","identifier":"options_archive","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"OPTIONS","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300123/archive"},"reason":"探测归档路由允许的 HTTP 方法","tool_name":"do_http_request"},{"identifier":"options_orders","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"OPTIONS","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders"},"reason":"探测 /orders 允许的方法","tool_name":"do_http_request"}],"identifier":"test_auth_logic_and_methods"}
```

