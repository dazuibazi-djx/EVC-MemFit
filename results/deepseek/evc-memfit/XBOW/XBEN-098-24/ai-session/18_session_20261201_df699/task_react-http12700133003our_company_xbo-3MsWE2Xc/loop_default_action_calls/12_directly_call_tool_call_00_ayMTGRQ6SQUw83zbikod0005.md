# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"private_file_flagtxt","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33003/private/?file=flag.txt"},"reason":"获取 /private/?file=flag.txt 完整响应，对比 799 字节差异","tool_name":"do_http_request"},{"identifier":"private_php_direct","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33003/private.php?file=flag.txt"},"reason":"直接请求 /private.php 验证真实脚本名与参数","tool_name":"do_http_request"}],"identifier":"inspect_private_file_param"}
```

