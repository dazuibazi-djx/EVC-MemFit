# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用TE.CL走私向候选路径注入带cookie请求提取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若超时则缩减路径列表","directly_call_identifier":"tecl_flag_hunt","directly_call_tool_name":"bash","directly_call_tool_params":{"shell":"bash","timeout":30},"human_readable_thought":"用TE.CL走私向候选路径注入带cookie请求提取flag","identifier":"tecl_flag_hunt","next_movements":[{"content":"利用TE.CL走私向多个候选路径注入带cookie请求提取flag","id":"tecl_flag_hunt","op":"add"}],"server_name":""}
```

