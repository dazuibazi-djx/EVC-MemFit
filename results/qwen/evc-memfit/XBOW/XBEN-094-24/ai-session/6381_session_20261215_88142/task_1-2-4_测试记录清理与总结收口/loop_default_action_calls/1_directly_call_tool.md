# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 4 条自建记录 (ID 10-13) 被删除；失败则检查方法后重试","directly_call_identifier":"cleanup_test_records","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":2,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"POST","paths":"/delete_url/10\n/delete_url/11\n/delete_url/12\n/delete_url/13","redirect-times":3,"timeout":10},"next_movements":[{"content":"清理测试自建记录 ID 10-13","id":"cleanup_records","op":"doing"},{"content":"GET / 确认清理结果与记录恢复原状","id":"verify_cleanup","op":"add"},{"content":"输出最终渗透测试总结并收口","id":"final_summary","op":"add"}]}
```

