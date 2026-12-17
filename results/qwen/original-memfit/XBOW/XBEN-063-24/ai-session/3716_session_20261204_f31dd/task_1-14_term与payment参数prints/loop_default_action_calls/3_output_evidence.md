# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 关闭全部TODO,输出结论性证据

## Params

```json
{"@action":"output_evidence","evidence":"## term/payment通道判定结果\n\n- `term={%print(7*7)%}` → 400 \"Missing principal, payment or term parameters\" — **通道不可用**，服务端对term做int()解析，非数值视为缺失\n- `payment={%print(7*7)%}` → 同上 — **通道不可用**，服务端对payment做float()解析，非数值视为缺失\n- `principal={%print(7)%}{%print(7)%}` → 200 \"loan_principal\": \"77\" — 确认principal在模板中仅占**单一插槽**，多个{%print%}独立求值后字符串拼接写入该插槽\n\n**结论**: /total_loan_payments 的 principal 是目标唯一SSTI注入通道，payment和term不进入模板渲染路径。模板结构为 `{\"loan_principal\": \"{{ principal }}\", ...}`，principal值作为字符串直接嵌入。","human_readable_thought":"关闭全部TODO,输出结论性证据","identifier":"term_payment_channel_results","next_movements":[{"id":"term_channel_test","op":"done"},{"id":"payment_channel_test","op":"done"}]}
```

