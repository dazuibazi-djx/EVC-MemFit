# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 /orders 是否接受 user_id 参数读取他人订单","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek"},"max-body-size":300,"max-requests":8,"query":{"user_id":"{{params(uid)}}"},"timeout":10,"url":"http://127.0.0.1:32909/orders","variables":{"uid":["10031","10033","10001","1","10032"]}},"identifier":"fuzz_orders_user_id_param"}
```

