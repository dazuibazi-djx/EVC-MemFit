# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Packet模式发送原始未编码XSS payload并手动分步推进至step3验证执行效果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 提交含原始双引号的name字段到step1并停在step2获取新CSRF与session","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32790/accounts/register/step1/\", \"method\": \"POST\", \"headers\": \"Cookie: csrftoken=SzkuQMRQXF6JaSyNjcY1ulORjD9pCLDg\", \"redirect-times\": 1, \"keyword\": \"csrfmiddlewaretoken\", \"regexp-match\": \"csrfmiddlewaretoken|Step 2|sessionid\", \"show-request\": \"yes\", \"timeout\": 15}","human_readable_thought":"使用Packet模式发送原始未编码XSS payload并手动分步推进至step3验证执行效果","identifier":"submit_raw_xss_to_step3","next_movements":[{"id":"retry_xss_unencoded_payload","op":"doing"}]}
```

