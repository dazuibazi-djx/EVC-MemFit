# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 访问草稿详情 /edit_draft/2 确认基线 200

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 200 且含 BaselineProbe01 与 UNIQMARK 标记；302 则会话失效重登","directly_call_identifier":"fetch_baseline_draft_detail","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/edit_draft/2"},"human_readable_thought":"访问草稿详情 /edit_draft/2 确认基线 200","identifier":"fetch_baseline_draft_detail"}
```

