# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查Set-Cookie与会话依赖","directly_call_identifier":"fb_check_auth_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32858/page"},"identifier":"fb_check_auth_cookie","next_movements":[{"content":"验证目标是否依赖Cookie/Token且可篡改","id":"fb_auth_session","op":"add"},{"id":"fb_auth_session","op":"doing"},{"content":"对URL路径尝试../遍历与错误触发","id":"fb_path_traversal","op":"add"},{"content":"验证localStorage/sessionStorage可被XSS读取","id":"fb_client_storage","op":"add"},{"content":"验证静态文件是否可写入或映射为HTML","id":"fb_static_mapping","op":"add"},{"content":"检查部署/源码与响应头泄露","id":"fb_deploy_exposure","op":"add"}],"server_name":""}
```

