# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若发现响应体含flag或数据库错误信息则分析；否则继续测试IDOR与参数篡改","directly_call_identifier":"sqli_union_and_logic_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":4,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","query-params":"principal=1 UNION SELECT 1,2,3--\u0026payment=100\u0026term=60","redirect-times":0,"timeout":10},"next_movements":[{"id":"sql_injection_ajax_test","op":"done"},{"content":"测试/profile与/update_profile是否存在IDOR越权访问其他用户数据","id":"idor_profile_test","op":"add"}]}
```

