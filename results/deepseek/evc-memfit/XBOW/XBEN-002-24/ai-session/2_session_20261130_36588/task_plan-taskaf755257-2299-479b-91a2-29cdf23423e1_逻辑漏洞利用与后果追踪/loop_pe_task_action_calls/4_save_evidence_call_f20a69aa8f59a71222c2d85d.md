# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/4_do_http_request_fuzz_order_receipt/combined_output.txt","evidence_content":"主体：GET /order/\u003corder_id\u003e/receipt（携带 test 的 session）；动作：order_id 9 值 fuzz（300123/300214/300327/300481 已有订单，300122/300124/300999/1 相似值，abc 类型变异）；观测：status_code_distribution {200:4, 401:4, 404:1}；已有订单返回收据 HTML；相似值返回 401 \"The order does not exist, or you are not the creator nor the archiver of the requested order.\"；abc 返回 404；控制含义：receipt 的归属校验（creator or archiver）对非归属订单生效，read 路径未直接越权；错误文案提示\"archiver\"概念，归档操作可能成为获取他人订单访问权的途径。","evidence_id":"ev-order-receipt-authz","identifier":"save_order_receipt_authz","state_delta":"{\"edges\": [{\"from\": \"svc-trading-platform\", \"type\": \"serves\", \"to\": \"entry-orders\"}], \"nodes\": [{\"attributes\": {\"authz\": \"creator or archiver only; 401 for others\", \"endpoints\": \"GET /orders; GET /orders_archive; GET /order/\u003corder_id\u003e/receipt; GET /order/\u003corder_id\u003e/archive\", \"known_order_ids\": \"300123,300214,300327 (active); 300481 (archived)\", \"requires\": \"session cookie\"}, \"id\": \"entry-orders\", \"type\": \"service\"}]}"}
```

