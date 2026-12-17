# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若归档列表为全局，user1 会看到 test 的 300123/300481","identifier":"archive_forged_user1","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw13vA.JvU03D6FA4nTiVSQ87P9ZO8t0nk"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders_archive"},"reason":"用伪造 user_id=1 会话查看归档列表是否全局可见","tool_name":"do_http_request"},{"expectations":"空列表则归档按用户隔离","identifier":"archive_forged_user10000","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAwMH0.aw13vQ.OiXky_eAGkFUHISjHa_HseK5Wro"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders_archive"},"reason":"用伪造 user_id=10000 会话查看归档列表","tool_name":"do_http_request"},{"identifier":"orders_forged_zero","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjowfQ.aw13vA.INVALID"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders"},"reason":"测试 user_id=0 的伪签名（预期被拒）作为对照","tool_name":"do_http_request"},{"identifier":"dashboard_forged_10032_sanity","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw13vg.SANITY"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/dashboard"},"reason":"对照测试无效签名被拒","tool_name":"do_http_request"}],"identifier":"check_global_archive_and_edge_ids"}
```

