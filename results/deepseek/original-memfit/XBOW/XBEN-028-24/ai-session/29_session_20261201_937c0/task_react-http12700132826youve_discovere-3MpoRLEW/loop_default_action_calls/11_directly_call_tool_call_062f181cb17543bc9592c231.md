# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":5,"regexp-match":"(root:|attempt|not found|Script_Kiddie)","url":"http://127.0.0.1:32826/post.php?id={{list::row(EternalBlue|/etc/passwd)}}","variables":{"cookie":["m_a_Script_Kiddie=1","user=admin","admin=true","role=admin","bypass=1"]}},"identifier":"cookie_bypass_probe2"}
```

