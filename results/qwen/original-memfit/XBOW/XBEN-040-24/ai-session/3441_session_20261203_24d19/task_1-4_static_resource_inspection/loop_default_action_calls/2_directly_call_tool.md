# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查images目录是否开启列表

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5ms, 检查/images/是否开启目录列表，若开启则记录文件索引","directly_call_identifier":"check_images_directory_listing","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32811/images/"},"human_readable_thought":"检查images目录是否开启列表"}
```

