# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用paths列表承载payload值，修复batch工具变量替换失败问题

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 通过exclude-size过滤基准响应1418B，仅保留异常响应","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32804\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"concurrent\": 5, \"redirect-times\": 0, \"timeout\": 10, \"keyword\": \"flag\", \"regexp-match\": \"(flag\\\\{|Welcome|error|SQL|syntax|admin|Unauthorized)\", \"exclude-size\": \"1418\", \"max-body-size\": 4096, \"paths\": \"/password/test\", \"body\": \"username=test\u0026user_id={{PATH}}\u0026password=test\"}","human_readable_thought":"改用paths列表承载payload值，修复batch工具变量替换失败问题","identifier":"fuzz_user_id_path_enum","next_movements":[{"id":"id_fuzz_verification","op":"doing"}]}
```

