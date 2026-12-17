# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 从批量请求结果中提取非标准REST API命名空间","directly_call_identifier":"parse_rest_api_namespaces","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -oP '\"namespace\"\\s*:\\s*\"[^\"]+\"' /home/djx/yakit-projects/temp/475082769-result.stdout.txt | sort -u | head -50","timeout":10},"next_movements":[{"id":"wp_cve_rce_verify","op":"done"},{"id":"locate_rce_vector","op":"doing"}]}
```

