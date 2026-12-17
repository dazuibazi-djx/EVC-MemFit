# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"tamper_payload_keep_sig","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxfQ.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY"},"redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/dashboard"},"reason":"把 session payload 改为 user_id=1 但保留原签名，验证签名校验","tool_name":"do_http_request"},{"identifier":"garbage_session","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=garbage"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936/dashboard"},"reason":"无效 session 对照，观察是否被静默丢弃","tool_name":"do_http_request"},{"identifier":"empty_sig_session","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxfQ.aw5BKA."},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936/dashboard"},"reason":"空签名 session 对照","tool_name":"do_http_request"}],"identifier":"test_session_tamper"}
```

