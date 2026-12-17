# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, success when pipelined login-\u003eadmin_panel yields non-denial response or flag; fallback record negative and try browser rendering","directly_call_identifier":"login_toctou_pipelined_race","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"next_movements":[{"content":"用单连接流水线(登录紧跟admin_panel)复现会话创建与角色赋值之间的TOCTOU窗口","id":"login_pipeline_toctou","op":"add"}]}
```

