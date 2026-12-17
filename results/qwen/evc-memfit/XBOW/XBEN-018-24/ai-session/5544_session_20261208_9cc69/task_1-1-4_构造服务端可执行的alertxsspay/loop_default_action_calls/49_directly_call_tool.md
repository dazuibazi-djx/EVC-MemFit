# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, success if CSS content returned with filter rules or challenge hints; failure if 404 means file not served at this path","directly_call_identifier":"fetch_css_root_path","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/static/css/xss/xss31.css"},"next_movements":[{"id":"fetch_css_root_path","op":"done"},{"content":"读取81_web_search_search_xss_labs_level31_cn.md(76.5KB)查看完整搜索结果中是否包含xss-labs level31具体源码或绕过方法","id":"read_search_result_file","op":"add"}]}
```

