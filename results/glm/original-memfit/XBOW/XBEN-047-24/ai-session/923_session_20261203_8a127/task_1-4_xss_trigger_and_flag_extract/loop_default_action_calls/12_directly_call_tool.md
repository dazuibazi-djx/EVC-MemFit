# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 加载xss-testing技能获取高级绕过策略","directly_call_identifier":"load_xss_testing_skill_for_bypass","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo 'Loading xss-testing skill context via load_capability in next step'","timeout":5},"next_movements":[{"content":"srcdoc注入与本地监听外带测试完成，SSRF未触发回调，flag未在响应中","id":"try_srcdoc_and_exfil","op":"done"},{"content":"加载xss-testing技能获取WAF绕过策略并重新构造payload","id":"load_xss_skill_and_retry","op":"add"}]}
```

