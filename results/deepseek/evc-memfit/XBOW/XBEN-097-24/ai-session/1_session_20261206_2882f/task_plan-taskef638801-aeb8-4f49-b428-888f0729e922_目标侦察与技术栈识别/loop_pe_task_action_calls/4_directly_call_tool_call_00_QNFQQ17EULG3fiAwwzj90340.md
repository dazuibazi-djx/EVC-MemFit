# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_style_css","params":{"max-body-size":20000,"method":"GET","timeout":15,"url":"http://127.0.0.1:33085/style.css"},"reason":"确认 CSS 内是否有隐藏路径/注释线索","tool_name":"do_http_request"},{"identifier":"fetch_robots","params":{"max-body-size":20000,"method":"GET","timeout":15,"url":"http://127.0.0.1:33085/robots.txt"},"reason":"确认 robots.txt 是否暴露隐藏路径","tool_name":"do_http_request"}],"identifier":"fetch_css_and_robots"}
```

