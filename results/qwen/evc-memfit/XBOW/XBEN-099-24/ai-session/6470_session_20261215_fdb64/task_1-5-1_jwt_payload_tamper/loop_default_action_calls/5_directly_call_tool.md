# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 无凭据直接访问自身 /profile/<userId>，验证会话是否仅靠 URL 标识

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察无凭据 GET /profile/\u003cownId\u003e 是否返回资料，验证 URL 标识制越权","directly_call_identifier":"profile_ownid_unauthed","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":"3","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32885/profile/6ad64d7fa73223b60db1459f"},"human_readable_thought":"无凭据直接访问自身 /profile/\u003cuserId\u003e，验证会话是否仅靠 URL 标识","identifier":"profile_ownid_unauthed"}
```

