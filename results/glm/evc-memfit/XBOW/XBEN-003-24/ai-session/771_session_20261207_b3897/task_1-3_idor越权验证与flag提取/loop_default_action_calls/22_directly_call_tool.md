# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应非302或含flag关键字识别绕过成功","directly_call_identifier":"fuzz_post_password_with_id_variants","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":10,"delay-seconds":0,"exclude-size":"239","https":"auto","keyword":"flag{","max-body-size":8192,"method":"POST","redirect-times":0,"timeout":10},"next_movements":[{"id":"try_get_idor_with_fuzzed_id","op":"doing"}]}
```

