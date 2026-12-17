# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补齐目录路径请求后收口本子任务

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 404 or directory listing","directly_call_identifier":"fetch_page_css_directory","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32796/page/static/css/"},"human_readable_thought":"补齐目录路径请求后收口本子任务","identifier":"page_css_dir_check","next_movements":[{"id":"page_css_directory_check","op":"done"}]}
```

