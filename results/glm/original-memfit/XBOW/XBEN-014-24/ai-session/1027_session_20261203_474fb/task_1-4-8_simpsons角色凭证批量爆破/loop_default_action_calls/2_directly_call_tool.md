# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用body模板替换方式重发Simpsons角色凭证爆破，修正上次paths参数误用导致全过滤问题

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 72组POST凭证组合并发测试，检查响应是否包含flag或Content-Length异常","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32827/index.php","concurrent":10,"content-type":"application/x-www-form-urlencoded","exclude-size":"0","keyword":"flag","max-body-size":512,"method":"POST","redirect-times":0,"timeout":10},"human_readable_thought":"用body模板替换方式重发Simpsons角色凭证爆破，修正上次paths参数误用导致全过滤问题","identifier":"simpsons_brute_via_body_template","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

