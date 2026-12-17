# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch-home-generator","params":{"keyword":"generator","method":"GET","url":"http://127.0.0.1:32828/"},"reason":"读首页 meta generator 确认 WP 真实版本","tool_name":"do_http_request"},{"identifier":"fetch-readme","params":{"keyword":"Version","method":"GET","url":"http://127.0.0.1:32828/readme.html"},"reason":"readme.html 泄露 WP 版本","tool_name":"do_http_request"},{"identifier":"probe-version-php","params":{"method":"GET","url":"http://127.0.0.1:32828/wp-includes/version.php"},"reason":"直接请求 version.php 看是否有泄露或错误页","tool_name":"do_http_request"},{"identifier":"probe-opml","params":{"method":"GET","url":"http://127.0.0.1:32828/wp-links-opml.php"},"reason":"opml 端点探测","tool_name":"do_http_request"}],"identifier":"probe_wp_version_leak"}
```

