# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST /add 提交书签，抓取服务端生成的 bookmarks cookie 编码样本

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 成功提交书签并观察响应 Set-Cookie 中服务端生成的 bookmarks 真实编码样本","directly_call_identifier":"add_bookmark_observe_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=test1\u0026url=http://example.com","redirect-times":0,"regexp-match":"(?i)set-cookie|error|exception","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32864/add"},"human_readable_thought":"POST /add 提交书签，抓取服务端生成的 bookmarks cookie 编码样本","next_movements":[{"id":"add_flow_cookie_observe","op":"doing"}]}
```

