# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, success when HTTP 200 response returned; watch for response delay \u003e5s indicating time-based SQLi. If delay \u003c5s, time-based SQLi likely not present.","directly_call_identifier":"test_sqli_time_blind_correct","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test' AND SLEEP(5)--","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"content":"继续SQL注入测试：已完成错误回显/布尔盲注，当前测试时间盲注，下一步测试UNION注入","id":"test_sqli","op":"doing"}]}
```

