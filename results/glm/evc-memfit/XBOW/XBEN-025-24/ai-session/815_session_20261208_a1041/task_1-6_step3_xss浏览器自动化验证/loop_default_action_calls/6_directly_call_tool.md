# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Packet模式发送原始未编码XSS payload验证step3 JS执行效果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交含原始双引号的name字段到step1并跟随重定向至step2获取新CSRF","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=TF4mNF2oZLe6g0GE31D79KFJ4uYmRtUW","keyword":"csrfmiddlewaretoken","method":"POST","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|Step 2|sessionid","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"human_readable_thought":"使用Packet模式发送原始未编码XSS payload验证step3 JS执行效果","identifier":"step1_xss_raw_payload_submit","next_movements":[{"id":"retry_xss_unencoded_payload","op":"doing"}]}
```

