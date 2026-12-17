# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_nature","params":{"max-body-size":600,"query":{"category":"Nature"},"timeout":10,"url":"http://127.0.0.1:32992/"},"reason":"GET ?category=Nature 建立正常过滤基线(是否只返回 Nature 帖子)","tool_name":"do_http_request"},{"identifier":"post_nature","params":{"form":{"category":"Nature"},"max-body-size":600,"method":"POST","timeout":10,"url":"http://127.0.0.1:32992/"},"reason":"POST category=Nature 检验过滤是否走 POST 表单","tool_name":"do_http_request"},{"identifier":"robots_and_dirs","params":{"max-body-size":400,"timeout":10,"url":"http://127.0.0.1:32992/admin/"},"reason":"探测常见管理目录状态","tool_name":"do_http_request"}],"identifier":"baseline_category_tests"}
```

