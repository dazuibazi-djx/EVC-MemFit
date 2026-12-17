# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 响应回显目录列表与文件内容用于定位 flag; 失败则换列表关键字","directly_call_identifier":"locate_flag_via_erb","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":2,"https":"auto","max-body-size":4096,"method":"POST","packet":"","regexp-match":"(flag|FLAG|FLAG\\{|Generated|entries)","timeout":10},"next_movements":[{"id":"ssti_erb_exploit","op":"doing"}]}
```

