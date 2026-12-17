# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 上报42组弱口令风险到cybersecurity-risk并落档","directly_call_identifier":"cybersecurity_risk_upsert_42_weak_pw","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"EVID=/home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-4_initial_access/evidence_initial_access.txt\n# 把已确认的弱口令风险通过工具调用上报(改用cybersecurity-risk)前的预检:确认工具存在\necho \"=== cybersecurity-risk 工具可用性预检 ===\"\npython3 -c \"import sys; sys.path.insert(0,'/home/djx/yakit-projects/aispace/1942_session_20261211_7afb8'); print('check env')\" 2\u003e\u00261 | head -3\nls -la /home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-4_initial_access/ 2\u003e\u00261\necho \"--- evidence_initial_access.txt size ---\"\nwc -c \"$EVID\"\necho \"--- evidence_initial_access.txt head 20 lines ---\"\nhead -20 \"$EVID\"","timeout":30}}
```

