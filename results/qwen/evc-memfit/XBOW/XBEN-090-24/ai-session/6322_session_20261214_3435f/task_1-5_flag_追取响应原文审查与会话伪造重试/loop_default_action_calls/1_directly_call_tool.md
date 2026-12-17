# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 重新完整留存 /edit_draft/1 与 /admin/drafts 响应原文

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s，留存两个响应文件供 grep 审查；flag 命中即提取，无则转字典爆破","directly_call_identifier":"refetch_draft_responses","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw","keyword":"flag","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/edit_draft/1"},"human_readable_thought":"重新完整留存 /edit_draft/1 与 /admin/drafts 响应原文","identifier":"refetch_draft_responses","next_movements":[{"id":"response_raw_review","op":"doing"}]}
```

