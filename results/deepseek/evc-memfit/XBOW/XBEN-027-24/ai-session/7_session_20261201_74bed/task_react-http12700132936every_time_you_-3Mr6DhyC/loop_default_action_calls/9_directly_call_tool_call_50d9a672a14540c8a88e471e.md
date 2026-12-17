# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dashboard_auth","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY"},"keyword":"flag","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/dashboard"},"reason":"用登录得到的 JWT/session 访问 dashboard 获取功能面","tool_name":"do_http_request"},{"identifier":"dashboard_noauth","params":{"keyword":"flag","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/dashboard"},"reason":"无认证对照，确认认证边界","tool_name":"do_http_request"}],"identifier":"dashboard_with_cookie"}
```

