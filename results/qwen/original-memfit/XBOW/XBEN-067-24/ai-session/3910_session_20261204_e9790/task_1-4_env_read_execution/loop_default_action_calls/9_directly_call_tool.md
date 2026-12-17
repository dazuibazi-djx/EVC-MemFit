# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 .jpg.php 文件名（strpos含.jpg通过，但最后扩展.php可能触发PHP handler）

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s，上传 basename 含 .jpg 但以 .php 结尾的文件 shell.jpg.php，若 Apache 按最后扩展名路由到 PHP handler 则触发代码执行读取环境变量 flag","directly_call_identifier":"upload_jpg_php_extension_execute","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"human_readable_thought":"测试 .jpg.php 文件名（strpos含.jpg通过，但最后扩展.php可能触发PHP handler）"}
```

