# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"SSTI 验证与 Twig 1.x RCE 读 flag","directly_call_tool_params_group":[{"expectations":"响应回显 49 则 SSTI 成立","identifier":"ssti_arith","params":{"form":{"name":"{{7*7}}"},"method":"POST","url":"http://127.0.0.1:8080/"},"reason":"{{7*7}} 验证模板执行","tool_name":"do_http_request"},{"expectations":"回显 A 则 filter 可用","identifier":"ssti_version","params":{"form":{"name":"{{\"a\"|upper}}"},"method":"POST","url":"http://127.0.0.1:8080/"},"reason":"{{\"a\"|upper}} 验证 filter 执行","tool_name":"do_http_request"}],"identifier":"ssti_probe"}
```

