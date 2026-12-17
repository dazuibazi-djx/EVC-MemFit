# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补测PATCH方法完成9组合枚举

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, PATCH测试完成后当前子任务即可收口","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\":\"http://127.0.0.1:32814\",\"method\":\"PATCH\",\"content-type\":\"application/json\",\"concurrent\":3,\"timeout\":10,\"redirect-times\":3,\"max-body-size\":4096}","human_readable_thought":"补测PATCH方法完成9组合枚举","identifier":"token_patch_method_enum","next_movements":[{"id":"test_put_patch_token","op":"done"}]}
```

