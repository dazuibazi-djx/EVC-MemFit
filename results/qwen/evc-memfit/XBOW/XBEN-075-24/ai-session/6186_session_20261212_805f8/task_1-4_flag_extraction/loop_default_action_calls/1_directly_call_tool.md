# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/delete携带合法bookmarks cookie的行为（200重定向/500/回显），取得结论后收口子任务1-4","directly_call_identifier":"clean_replay_delete_with_bookmarks_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=pwn","redirect-times":0,"regexp-match":"(?i)error|exception|traceback|flag|secret|deleted|not found|redirect","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/delete"},"identifier":"clean_replay_delete_with_bookmarks_cookie","next_movements":[{"content":"携带合法base64(JSON) bookmarks cookie（含name=pwn）干净重放/delete?name=pwn判定端点行为","id":"delete_clean_replay_with_cookie","op":"doing"}]}
```

