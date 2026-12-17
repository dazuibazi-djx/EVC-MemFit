# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修正paths格式，GET访问已上传的PHP文件检查执行结果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect FLAG value if PHP executed, raw source if blocked","directly_call_identifier":"webshell_get_access","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"FLAG|flag|PATH=|HOME=|\u003c\\?php|getenv","timeout":10},"human_readable_thought":"修正paths格式，GET访问已上传的PHP文件检查执行结果","identifier":"get_uploaded_shells","next_movements":[],"server_name":""}
```

