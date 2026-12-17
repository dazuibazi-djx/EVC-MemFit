# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 对三个已知端点执行PUT/PATCH/DELETE/OPTIONS方法测试，过滤405/404响应，关注非基线状态码或响应体差异","directly_call_identifier":"http_method_tamper_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":5,"delay-seconds":0,"exclude-code":"404,405","headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","https":"auto","keyword":"flag","max-body-size":4096,"method":"PUT","paths":"/dashboard\n/password/test\n/logout","redirect-times":0,"timeout":10},"next_movements":[{"content":"对/dashboard、/password/test、/logout执行PUT/PATCH/DELETE方法测试","id":"http_method_put_patch_delete","op":"add"},{"content":"对已知端点执行OPTIONS方法检查Allow头与隐藏功能","id":"http_method_options","op":"add"},{"content":"验证Host头注入与HTTP请求走私向量","id":"host_header_injection","op":"add"}]}
```

