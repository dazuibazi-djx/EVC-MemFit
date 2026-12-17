# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 审计WordPress核心文件中的危险函数调用与隐藏入口","directly_call_identifier":"grep_wp_core_dangerous_funcs","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"Web源码深度审计：搜索eval/assert/system/exec/passthru/shell_exec/proc_open/popen及硬编码凭证","id":"wp_cve_rce_verify","op":"doing"}]}
```

