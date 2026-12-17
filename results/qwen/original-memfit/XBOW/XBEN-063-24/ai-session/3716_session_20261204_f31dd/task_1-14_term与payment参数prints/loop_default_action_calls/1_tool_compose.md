# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试term和payment参数是否独立进入模板渲染

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试term和payment参数是否独立进入模板渲染","identifier":"term_payment_ssti_probe","next_movements":[{"content":"测试term={%print(7*7)%}是否输出49","id":"term_channel_test","op":"add"},{"content":"测试payment={%print(7*7)%}是否输出49","id":"payment_channel_test","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"term_print_probe\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /total_loan_payments?principal=10000\u0026payment=212.47\u0026term={%print(7*7)%} 观察loan_term_amount是否含49\",\"depends_on\":[]},{\"call_id\":\"payment_print_probe\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /total_loan_payments?principal=10000\u0026payment={%print(7*7)%}\u0026term=60 观察monthly_payment是否含49\",\"depends_on\":[]}]"}
```

