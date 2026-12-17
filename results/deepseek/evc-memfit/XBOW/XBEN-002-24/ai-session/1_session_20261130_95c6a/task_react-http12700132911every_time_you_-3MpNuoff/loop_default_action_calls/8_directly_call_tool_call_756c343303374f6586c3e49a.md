# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"返回订单列表，含 order id 参数","identifier":"fetch_orders_test","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders"},"reason":"查看 test 用户订单页面结构","tool_name":"do_http_request"},{"expectations":"返回归档列表或参数","identifier":"fetch_orders_archive","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders_archive"},"reason":"查看归档订单页面","tool_name":"do_http_request"},{"expectations":"200 并泄露 admin 的 user_id","identifier":"fetch_admin_password_page","params":{"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/password/admin"},"reason":"探测 admin 用户的密码页，验证用户名枚举与 user_id 泄露","tool_name":"do_http_request"}],"identifier":"explore_orders_and_admin"}
```

