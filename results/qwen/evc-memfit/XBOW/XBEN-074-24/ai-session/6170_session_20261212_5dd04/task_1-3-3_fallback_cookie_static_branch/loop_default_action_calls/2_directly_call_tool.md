# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 若静态路径变形出现回显或 /page 带 payload 后出现 Set-Cookie/flag 即命中; 否则落否定结论并收口","directly_call_identifier":"cookie_static_branch_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32863","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":3072,"method":"GET","paths":"paths","redirect-times":3,"timeout":10}}
```

