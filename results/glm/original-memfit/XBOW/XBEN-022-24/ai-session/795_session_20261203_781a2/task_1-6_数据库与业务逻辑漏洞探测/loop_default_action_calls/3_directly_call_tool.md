# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试session user_id篡改与profile IDOR越权访问

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若发现不同用户数据或flag则分析；否则结束当前子任务输出否定结论","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":4,"headers":"Cookie: session=eyJ1c2VyX2lkIjoyfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","paths":"/home\n/profile\n/loan_details\n/total_loan_payments?principal=10000\u0026payment=212.47\u0026term=60","redirect-times":0,"timeout":10},"human_readable_thought":"测试session user_id篡改与profile IDOR越权访问","identifier":"idor_user_enumeration_test","next_movements":[{"id":"idor_profile_test","op":"doing"}]}
```

