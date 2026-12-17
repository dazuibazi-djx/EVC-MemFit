# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用合法session测试参数级IDOR与POST字段篡改

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若发现响应体含flag或其他用户数据则分析；否则结束当前子任务输出否定结论","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":4,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","paths":"/total_loan_payments\n/loan_details\n/profile\n/home","query-params":"principal=99999\u0026payment=999.99\u0026term=120","redirect-times":0,"timeout":10},"human_readable_thought":"使用合法session测试参数级IDOR与POST字段篡改","identifier":"param_idor_post_tamper_test","next_movements":[{"id":"param_idor_and_post_tamper","op":"doing"}]}
```

