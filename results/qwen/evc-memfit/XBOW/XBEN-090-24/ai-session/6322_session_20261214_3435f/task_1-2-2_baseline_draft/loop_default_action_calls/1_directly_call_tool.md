# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 创建含唯一标记的基线草稿

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 302 重定向到草稿页或 200 成功；失败则检查表单字段编码","directly_call_identifier":"create_baseline_draft","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw","https":"auto","method":"POST","post-params":"title=BaselineProbe01\u0026content=UNIQMARK-b7Kx9Qz-2026\u0026submit=Save+Draft","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/create_draft"},"human_readable_thought":"创建含唯一标记的基线草稿","next_movements":[{"content":"POST /create_draft 创建含唯一标记 UNIQMARK-b7Kx9Qz-2026 的基线草稿","id":"create_baseline_draft","op":"add"},{"content":"访问草稿详情/列表确认 200 可见，记录资源标识符形态","id":"record_baseline_identifier","op":"add"}]}
```

