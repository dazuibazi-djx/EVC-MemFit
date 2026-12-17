# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch-readme-full","params":{"max-body-size":9000,"packet":"GET /readme.html HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0,"save-packet":true},"reason":"获取 readme.html 完整正文以确认 WP 版本","tool_name":"do_http_request"},{"identifier":"fetch-rss-generator","params":{"keyword":"generator","packet":"GET /?feed=rss2 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"RSS generator 泄露 WP 版本","tool_name":"do_http_request"},{"identifier":"fingerprint-wp-files","params":{"fuzztag":true,"max-requests":20,"packet":"GET {{list::row(/wp-includes/js/wp-emoji.js|/wp-includes/blocks/|/wp-includes/js/dist/components.js|/wp-admin/js/customize-controls.js|/wp-includes/sitemaps/providers/|/wp-includes/ID3/|/wp-includes/js/plupload/|/wp-includes/rest-api/|/wp-includes/blocks/latest-comments/|/wp-includes/Text/Diff/|/wp-includes/random_compat/|/wp-includes/js/codemirror/|/wp-admin/about.php|/wp-includes/certificates/|/wp-includes/images/media/archive.png|/wp-includes/blocks/file/block.json)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"按存在/缺失的核心文件组合指纹化 WP 真实版本","tool_name":"do_http_request"}],"identifier":"wp_version_fingerprint"}
```

