# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 访问已上传的PHP文件检查是否被解析执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect FLAG output if PHP executed, raw \u003c?php source if blocked","directly_call_identifier":"webshell_get_access","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/upload/shell.php\n/upload/shell.phtml\n/upload/shell.php5\n/upload/shell.PHP\n/upload/shell.png.php\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"regexp-match":"FLAG|flag|PATH=|HOME=|php_uname|uid=|\u003c\\?php","timeout":10},"human_readable_thought":"访问已上传的PHP文件检查是否被解析执行","identifier":"webshell_access_exec","next_movements":[],"server_name":""}
```

