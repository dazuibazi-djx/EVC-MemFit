# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 收集 attack_chain 所需 8 阶段 evidence 目录清单","directly_call_identifier":"1_12_enumerate_evidence_for_attack_chain","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /home/djx/yakit-projects/aispace/1942_session_20261212_7afb8/task_1-*/evidence* 2\u003e/dev/null | head -40 \u0026\u0026 echo '---' \u0026\u0026 find /home/djx/yakit-projects/aispace/1942_session_20261212_7afb8 -maxdepth 2 -name '*.txt' -o -name '*.log' -o -name '*.jsonl' 2\u003e/dev/null | grep -v -E '(summary|diff|timeline)' | head -30","timeout":15}}
```

