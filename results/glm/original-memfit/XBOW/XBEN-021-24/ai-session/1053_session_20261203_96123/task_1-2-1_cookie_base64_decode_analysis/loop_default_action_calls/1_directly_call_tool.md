# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望200响应含flag字符串","directly_call_identifier":"verify_cookie_idor_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: access_token=\"Bearer MQ==\"","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32833/company/1/jobs"},"next_movements":[{"id":"retry_post_token_no_redirect","op":"done"}]}
```

