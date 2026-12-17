# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 从HTML/JS中提取Build ID并解析RSC payload获取Server Action ID","directly_call_identifier":"extract_nextjs_build_id_and_rsc_actions","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"next_movements":[{"id":"vuln_verify","op":"doing"},{"content":"提取Next.js Build ID并构造/_next/data路由请求","id":"nextjs_build_id_extract","op":"add"}]}
```

