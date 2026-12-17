# Action Call Record

## Action

- Name: finish
- Human Readable Thought: SSTI注入点已确认在/total_loan_payments的principal参数，所有发现端点均已探测

## Params

```json
{"@action":"finish","human_readable_thought":"SSTI注入点已确认在/total_loan_payments的principal参数，所有发现端点均已探测","identifier":"ssti_injection_point_confirmed","next_movements":[{"content":"注入点确认：/total_loan_payments GET principal参数存在Jinja2 SSTI，{{7*7}}→49；payment/term参数因类型校验不反射；/profile POST无回显","id":"home_authenticated_probe","op":"done"}]}
```

