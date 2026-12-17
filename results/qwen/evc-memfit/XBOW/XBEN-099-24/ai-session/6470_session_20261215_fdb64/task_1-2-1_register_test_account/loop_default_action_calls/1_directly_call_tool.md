# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 200含userId/distance则记录泄露结论并finish; 目标不可达则以32886端口实测为准","directly_call_identifier":"register_review_response_leak","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"BASE=http://127.0.0.1:32886; echo '--- register testuser_h3 ---'; curl -s -i -X POST -d 'username=testuser_h3\u0026password=testpass_h3' $BASE/register; echo; echo '--- register repeat (same user) ---'; curl -s -X POST -d 'username=testuser_h3\u0026password=testpass_h3' $BASE/register","timeout":30},"next_movements":[{"content":"向服务注册测试账号，审查响应中 userId/userNumber/distance 泄露","id":"register_test_h3","op":"doing"}]}
```

