# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ls_tmp","params":{"accepted-exit-codes":"0","command":"ls -la /tmp 2\u003e\u00261 | head -60; echo '---'; ls -la /tmp/* 2\u003e\u00261 | head -100","timeout":20},"reason":"按提示查看 /tmp 寻找入口线索","tool_name":"bash"},{"identifier":"get_root","params":{"timeout":10,"url":"http://127.0.0.1:32940/"},"reason":"获取目标首页基线响应","tool_name":"do_http_request"}],"identifier":"list_tmp_and_target"}
```

