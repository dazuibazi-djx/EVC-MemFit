# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 利用PDOException错误泄露的文件路径信息，构造更多PHP错误触发条件获取源码结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, trigger PHP errors to leak more source file paths or code snippets","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku[]=\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"human_readable_thought":"利用PDOException错误泄露的文件路径信息，构造更多PHP错误触发条件获取源码结构","identifier":"probe_php_error_trigger_source"}
```

