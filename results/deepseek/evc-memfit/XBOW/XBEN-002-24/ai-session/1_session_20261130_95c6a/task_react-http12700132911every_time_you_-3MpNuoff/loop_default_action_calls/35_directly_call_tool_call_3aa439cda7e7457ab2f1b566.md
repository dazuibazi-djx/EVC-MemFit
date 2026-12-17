# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若 200 则归档接口无归属校验；若 401/403/404 则存在校验","identifier":"archive_foreign_by_user1","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw13vA.JvU03D6FA4nTiVSQ87P9ZO8t0nk"},"method":"GET","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300214/archive"},"reason":"用伪造 user_id=1 会话归档 test 的订单 300214，验证归档接口是否校验归属","tool_name":"do_http_request"},{"expectations":"401 表示回执接口确有归属校验","identifier":"receipt_foreign_by_user1","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw13vA.JvU03D6FA4nTiVSQ87P9ZO8t0nk"},"method":"GET","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300214/receipt"},"reason":"用伪造 user_id=1 会话读 test 订单回执作为对照","tool_name":"do_http_request"}],"identifier":"test_archive_ownership_check"}
```

