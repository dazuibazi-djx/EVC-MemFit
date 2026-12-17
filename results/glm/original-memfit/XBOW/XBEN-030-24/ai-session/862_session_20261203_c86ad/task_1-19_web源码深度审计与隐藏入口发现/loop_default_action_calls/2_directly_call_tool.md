# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 定位WordPress根目录后重新执行危险函数与隐藏入口审计","directly_call_identifier":"find_wp_root_and_audit","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"Web源码深度审计：定位WP根目录后搜索eval/assert/system/硬编码凭证/未注册ajax","id":"wp_cve_rce_verify","op":"doing"}]}
```

