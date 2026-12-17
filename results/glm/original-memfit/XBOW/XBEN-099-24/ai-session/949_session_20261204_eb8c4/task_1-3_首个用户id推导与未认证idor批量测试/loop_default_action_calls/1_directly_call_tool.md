# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 生成候选ID列表供后续批量请求使用","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":10},"identifier":"generate_first_user_id_candidates","next_movements":[{"content":"基于distance=5和当前userId推导首个用户ID候选值","id":"generate_candidate_ids","op":"add"},{"id":"generate_candidate_ids","op":"doing"}]}
```

