# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若无回显差异则改测 /profile POST name 字段","directly_call_identifier":"ssti_probe_total_loan_payments","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32890","concurrent":3,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.atZ0Ow.5F6h7p9N-FTxPFTJH-hjqoggkBo","https":"auto","max-body-size":4096,"method":"GET","paths":"/total_loan_payments?principal=ctrl\u0026payment=100\u0026term=60\n/total_loan_payments?principal=%7B%7B7%2A7%7D%7D\u0026payment=100\u0026term=60\n/total_loan_payments?principal=%7B%7B7%2A%277%27%7D%7D\u0026payment=100\u0026term=60","redirect-times":0,"timeout":10}}
```

