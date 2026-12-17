# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"wp_homepage","params":{"max-body-size":6000,"timeout":15,"url":"http://127.0.0.1:32943/"},"reason":"获取首页响应、Server 头与生成器版本","tool_name":"do_http_request"},{"identifier":"wp_readme","params":{"max-body-size":3000,"timeout":15,"url":"http://127.0.0.1:32943/readme.html"},"reason":"读取 readme.html 确认 WordPress 版本","tool_name":"do_http_request"},{"identifier":"wp_json","params":{"max-body-size":3000,"timeout":15,"url":"http://127.0.0.1:32943/wp-json/"},"reason":"检查 REST API 是否开放及命名空间线索","tool_name":"do_http_request"}],"identifier":"wp_home_and_probe"}
```

